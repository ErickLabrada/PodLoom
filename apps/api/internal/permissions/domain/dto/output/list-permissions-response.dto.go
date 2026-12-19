package permissions

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type ListPermissionsResponse struct {
	commonDtos.BaseResponse
	Data []PermissionData
}
