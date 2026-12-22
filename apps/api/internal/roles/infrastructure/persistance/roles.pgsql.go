package roles

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const roleQuery = `
        SELECT r.id::text, r.name, r.description,
            (SELECT count(*) FROM user_roles ur JOIN users u ON u.id = ur.user_id WHERE ur.role_id = r.id AND u.deleted_at IS NULL)::int,
            COALESCE((
                SELECT json_agg(json_build_object('ID', p.id, 'Name', p.name, 'Description', p.description) ORDER BY p.name)
                FROM role_permissions rp JOIN permissions p ON p.id = rp.permission_id
                WHERE rp.role_id = r.id
            ), '[]')
        FROM roles r
        WHERE r.deleted_at IS NULL
    `

func scanRole(row pgx.Row) (*dtos.RoleDto, error) {
	var role dtos.RoleDto
	if err := row.Scan(&role.ID, &role.Name, &role.Description, &role.UserCount, &role.Permissions); err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *Repository) ListRoles(ctx context.Context) ([]dtos.RoleDto, error) {
	rows, err := r.db.Query(ctx, roleQuery+` ORDER BY lower(r.name)`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dtos.RoleDto, error) {
		role, err := scanRole(row)
		if err != nil {
			return dtos.RoleDto{}, err
		}
		return *role, nil
	})
}

func (r *Repository) GetRole(ctx context.Context, id string) (*dtos.RoleDto, error) {
	return scanRole(r.db.QueryRow(ctx, roleQuery+` AND r.id = $1`, id))
}

func (r *Repository) CreateRole(ctx context.Context, name, description string, permissionIDs []string) (*dtos.RoleDto, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO roles (name, description) VALUES ($1, $2) RETURNING id::text`, name, description).Scan(&id)
		if err != nil {
			return err
		}
		return insertPermissions(ctx, tx, id, permissionIDs)
	})
	if err != nil {
		return nil, err
	}
	return r.GetRole(ctx, id)
}

func (r *Repository) UpdateRole(ctx context.Context, id, name, description string) (*dtos.RoleDto, error) {
	var updated string
	err := r.db.QueryRow(ctx, `UPDATE roles SET name = $2, description = $3 WHERE id = $1 AND deleted_at IS NULL RETURNING id::text`, id, name, description).Scan(&updated)
	if err != nil {
		return nil, err
	}
	return r.GetRole(ctx, updated)
}

func (r *Repository) SetRolePermissions(ctx context.Context, id string, permissionIDs []string) (*dtos.RoleDto, error) {
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var locked string
		if err := tx.QueryRow(ctx, `SELECT id::text FROM roles WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&locked); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, id); err != nil {
			return err
		}
		return insertPermissions(ctx, tx, id, permissionIDs)
	})
	if err != nil {
		return nil, err
	}
	return r.GetRole(ctx, id)
}

func (r *Repository) DeleteRole(ctx context.Context, id string) ([]string, error) {
	var affected []string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
            SELECT ur.user_id::text FROM user_roles ur JOIN users u ON u.id = ur.user_id
            WHERE ur.role_id = $1 AND u.deleted_at IS NULL
        `, id)
		if err != nil {
			return err
		}
		if affected, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return err
		}
		var deleted string
		return tx.QueryRow(ctx, `UPDATE roles SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL RETURNING id::text`, id).Scan(&deleted)
	})
	if err != nil {
		return nil, err
	}
	if affected == nil {
		affected = []string{}
	}
	return affected, nil
}

func (r *Repository) FindPermissionIDs(ctx context.Context, ids []string) ([]string, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text FROM permissions WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func insertPermissions(ctx context.Context, tx pgx.Tx, roleID string, permissionIDs []string) error {
	if len(permissionIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
        INSERT INTO role_permissions (role_id, permission_id)
        SELECT $1, unnest($2::uuid[])
    `, roleID, permissionIDs)
	return err
}
