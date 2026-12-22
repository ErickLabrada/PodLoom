package users

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

const userColumns = `
        u.id::text, u.username, u.email, u.password, u.names, u.last_names,
        COALESCE(u.profile_picture_key, ''), u.must_change_password, u.created_at,
        COALESCE((
            SELECT json_agg(json_build_object('ID', r.id, 'Name', r.name) ORDER BY r.name)
            FROM user_roles ur JOIN roles r ON r.id = ur.role_id
            WHERE ur.user_id = u.id AND r.deleted_at IS NULL
        ), '[]'),
        COALESCE((
            SELECT json_agg(json_build_object('PermissionID', p.id, 'Name', p.name, 'ExpiresAt', up.expires_at) ORDER BY p.name)
            FROM user_permissions up JOIN permissions p ON p.id = up.permission_id
            WHERE up.user_id = u.id AND up.expires_at > now()
        ), '[]')
    `

func scanUser(row pgx.Row) (*dtos.UserDto, error) {
	var u dtos.UserDto
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Names, &u.LastNames,
		&u.ProfilePictureKey, &u.MustChangePassword, &u.CreatedAt, &u.Roles, &u.Permissions)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) ListUsers(ctx context.Context, limit int, offset int) ([]dtos.UserDto, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM users WHERE deleted_at IS NULL`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `SELECT `+userColumns+` FROM users u WHERE u.deleted_at IS NULL ORDER BY u.created_at, u.id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.UserDto, error) {
		u, err := scanUser(row)
		if err != nil {
			return dtos.UserDto{}, err
		}
		return *u, nil
	})
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *Repository) GetUser(ctx context.Context, id string) (*dtos.UserDto, error) {
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL`, id))
}

func (r *Repository) CreateUser(ctx context.Context, user dtos.UserDto) (*dtos.UserDto, error) {
	var id string
	err := r.db.QueryRow(ctx, `
        INSERT INTO users (username, email, password, names, last_names, must_change_password)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id::text
    `, user.Username, user.Email, user.Password, user.Names, user.LastNames, user.MustChangePassword).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetUser(ctx, id)
}

func (r *Repository) UpdateUser(ctx context.Context, user dtos.UserDto) (*dtos.UserDto, error) {
	tag, err := r.db.Exec(ctx, `
        UPDATE users
        SET username = $2, email = $3, names = $4, last_names = $5, updated_at = now()
        WHERE id = $1 AND deleted_at IS NULL
    `, user.ID, user.Username, user.Email, user.Names, user.LastNames)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, pgx.ErrNoRows
	}
	return r.GetUser(ctx, user.ID)
}

func (r *Repository) DeleteUser(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		// Locked first, so a project being handed to this user is either
		// seen below or refused.
		var locked string
		err := tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&locked)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
            UPDATE users SET deleted_at = now(), updated_at = now()
            WHERE id = $1 AND NOT EXISTS (SELECT 1 FROM projects WHERE manager_id = $1 AND deleted_at IS NULL)
        `, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		_, err = tx.Exec(ctx, `UPDATE api_keys SET active = FALSE WHERE user_id = $1 AND active`, id)
		return err
	})
}

func (r *Repository) ManagesProjects(ctx context.Context, id string) (bool, error) {
	var manages bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM projects WHERE manager_id = $1 AND deleted_at IS NULL)`, id).Scan(&manages)
	return manages, err
}

func (r *Repository) SetPassword(ctx context.Context, id string, hash string, mustChange bool) error {
	return r.execOne(ctx, `UPDATE users SET password = $2, must_change_password = $3, updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, id, hash, mustChange)
}

func (r *Repository) SetProfilePictureKey(ctx context.Context, id string, key string) error {
	return r.execOne(ctx, `UPDATE users SET profile_picture_key = NULLIF($2, ''), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, id, key)
}

// Runs a statement that must touch exactly one user.
func (r *Repository) execOne(ctx context.Context, query string, args ...any) error {
	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *Repository) SetUserRoles(ctx context.Context, id string, roleIDs []string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var locked string
		if err := tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&locked); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, id); err != nil {
			return err
		}
		if len(roleIDs) == 0 {
			return nil
		}
		_, err := tx.Exec(ctx, `INSERT INTO user_roles (user_id, role_id) SELECT $1, unnest($2::uuid[])`, id, roleIDs)
		return err
	})
}

func (r *Repository) FindRoles(ctx context.Context, ids []string) ([]dtos.RoleRefDto, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text, name FROM roles WHERE id = ANY($1::uuid[]) AND deleted_at IS NULL ORDER BY name`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[dtos.RoleRefDto])
}

func (r *Repository) PermissionExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM permissions WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

func (r *Repository) ListGrants(ctx context.Context, userID string) ([]dtos.GrantDto, error) {
	var found string
	if err := r.db.QueryRow(ctx, `SELECT id::text FROM users WHERE id = $1 AND deleted_at IS NULL`, userID).Scan(&found); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `
        SELECT p.id::text, p.name, up.expires_at
        FROM user_permissions up JOIN permissions p ON p.id = up.permission_id
        WHERE up.user_id = $1 AND up.expires_at > now()
        ORDER BY p.name
    `, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[dtos.GrantDto])
}

func (r *Repository) UpsertGrant(ctx context.Context, userID, permissionID string, expiresAt time.Time) error {
	_, err := r.db.Exec(ctx, `
        INSERT INTO user_permissions (user_id, permission_id, expires_at) VALUES ($1, $2, $3)
        ON CONFLICT (user_id, permission_id) DO UPDATE SET expires_at = EXCLUDED.expires_at, granted_at = now()
    `, userID, permissionID, expiresAt)
	return err
}

func (r *Repository) DeleteGrant(ctx context.Context, userID, permissionID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM user_permissions WHERE user_id = $1 AND permission_id = $2`, userID, permissionID)
	return err
}
