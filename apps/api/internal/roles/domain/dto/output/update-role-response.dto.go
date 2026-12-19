package roles

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type UpdateRoleResponse struct {
	commonDtos.BaseResponse
	Data RoleData
}
