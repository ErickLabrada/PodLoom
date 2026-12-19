package roles

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type DeleteRoleResponse struct {
	commonDtos.BaseResponse
	Data DeletedRoleData
}
