package roles

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type ListRolesResponse struct {
	commonDtos.BaseResponse
	Data []RoleData
}
