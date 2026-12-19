package roles

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/roles/domain/dto/input"
)

type RolesInterface interface {
	ListRoles(ctx context.Context, req input.ListRolesRequest) ([]dtos.RoleDto, error)
	GetRole(ctx context.Context, req input.GetRoleRequest) (*dtos.RoleDto, error)
	CreateRole(ctx context.Context, req input.CreateRoleRequest) (*dtos.RoleDto, error)
	UpdateRole(ctx context.Context, req input.UpdateRoleRequest) (*dtos.RoleDto, error)
	SetRolePermissions(ctx context.Context, req input.SetRolePermissionsRequest) (*dtos.RoleDto, error)
	DeleteRole(ctx context.Context, req input.DeleteRoleRequest) (*dtos.DeletedRoleDto, error)
}
