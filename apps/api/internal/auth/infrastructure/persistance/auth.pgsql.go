package auth

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

const selectUser = `
        SELECT id::text, username, email, password, names, last_names, COALESCE(profile_picture_key, ''), must_change_password
        FROM users
        WHERE deleted_at IS NULL
    `

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*dtos.UserDto, error) {
	return r.getUser(ctx, selectUser+`AND lower(email) = lower($1)`, email)
}

func (r *Repository) GetUser(ctx context.Context, id string) (*dtos.UserDto, error) {
	return r.getUser(ctx, selectUser+`AND id = $1`, id)
}

func (r *Repository) getUser(ctx context.Context, query string, arg string) (*dtos.UserDto, error) {
	var u dtos.UserDto

	err := r.db.QueryRow(ctx, query, arg).Scan(
		&u.ID, &u.Username, &u.Email, &u.Password, &u.Names, &u.LastNames, &u.ProfilePictureKey, &u.MustChangePassword,
	)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
        SELECT r.id::text, r.name
        FROM user_roles ur JOIN roles r ON r.id = ur.role_id
        WHERE ur.user_id = $1 AND r.deleted_at IS NULL
        ORDER BY r.name
    `, u.ID)
	if err != nil {
		return nil, err
	}
	u.Roles, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.Role, error) {
		var role dtos.Role
		err := row.Scan(&role.ID, &role.Name)
		return role, err
	})
	if err != nil {
		return nil, err
	}

	rows, err = r.db.Query(ctx, `
        SELECT p.id::text, p.name, up.expires_at
        FROM user_permissions up JOIN permissions p ON p.id = up.permission_id
        WHERE up.user_id = $1 AND up.expires_at > now()
        ORDER BY p.name
    `, u.ID)
	if err != nil {
		return nil, err
	}
	u.Permissions, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.Permission, error) {
		var p dtos.Permission
		err := row.Scan(&p.ID, &p.Name, &p.ExpiresAt)
		return p, err
	})
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *Repository) GetRole(ctx context.Context, id string) (*dtos.Role, error) {
	var role dtos.Role

	err := r.db.QueryRow(ctx, `
        SELECT id::text, name FROM roles WHERE id = $1 AND deleted_at IS NULL
    `, id).Scan(&role.ID, &role.Name)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
        SELECT p.id::text, p.name
        FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id
        WHERE rp.role_id = $1
        ORDER BY p.name
    `, id)
	if err != nil {
		return nil, err
	}
	role.Permissions, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.Permission, error) {
		var p dtos.Permission
		err := row.Scan(&p.ID, &p.Name)
		return p, err
	})
	if err != nil {
		return nil, err
	}

	return &role, nil
}
