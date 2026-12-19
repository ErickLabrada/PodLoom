package users

import (
	"context"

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
            SELECT array_agg(r.name ORDER BY r.name)
            FROM user_roles ur JOIN roles r ON r.id = ur.role_id
            WHERE ur.user_id = u.id
        ), '{}')
    `

func scanUser(row pgx.Row) (*dtos.UserDto, error) {
	var u dtos.UserDto
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Names, &u.LastNames,
		&u.ProfilePictureKey, &u.MustChangePassword, &u.CreatedAt, &u.Roles)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) ListUsers(ctx context.Context, limit int, offset int) ([]dtos.UserDto, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `SELECT `+userColumns+` FROM users u ORDER BY u.created_at, u.id LIMIT $1 OFFSET $2`, limit, offset)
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
	return scanUser(r.db.QueryRow(ctx, `SELECT `+userColumns+` FROM users u WHERE u.id = $1`, id))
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
        WHERE id = $1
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
	return r.execOne(ctx, `DELETE FROM users WHERE id = $1`, id)
}

func (r *Repository) SetPassword(ctx context.Context, id string, hash string, mustChange bool) error {
	return r.execOne(ctx, `UPDATE users SET password = $2, must_change_password = $3, updated_at = now() WHERE id = $1`, id, hash, mustChange)
}

func (r *Repository) SetProfilePictureKey(ctx context.Context, id string, key string) error {
	return r.execOne(ctx, `UPDATE users SET profile_picture_key = NULLIF($2, ''), updated_at = now() WHERE id = $1`, id, key)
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
