package roles

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto"
)

// Missing roles come back as pgx.ErrNoRows; a taken name as the database's
// unique violation (*pgconn.PgError, code 23505).
type RolesRepository interface {
	ListRoles(ctx context.Context) ([]dtos.RoleDto, error)
	GetRole(ctx context.Context, id string) (*dtos.RoleDto, error)
	CreateRole(ctx context.Context, name, description string, permissionIDs []string) (*dtos.RoleDto, error)
	UpdateRole(ctx context.Context, id, name, description string) (*dtos.RoleDto, error)
	SetRolePermissions(ctx context.Context, id string, permissionIDs []string) (*dtos.RoleDto, error)
	// Returns the ids of the users who had the role.
	DeleteRole(ctx context.Context, id string) ([]string, error)
	// Returns the ids among the given ones that exist.
	FindPermissionIDs(ctx context.Context, ids []string) ([]string, error)
}
