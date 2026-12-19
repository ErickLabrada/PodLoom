package permissions

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto/input"
)

// Read only: permissions are added in db/seed.sql, never through the API.
type PermissionsInterface interface {
	ListPermissions(ctx context.Context, req input.ListPermissionsRequest) ([]dtos.PermissionDto, error)
}
