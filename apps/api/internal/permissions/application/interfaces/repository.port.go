package permissions

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/permissions/domain/dto"
)

type PermissionsRepository interface {
	ListPermissions(ctx context.Context) ([]dtos.PermissionDto, error)
}
