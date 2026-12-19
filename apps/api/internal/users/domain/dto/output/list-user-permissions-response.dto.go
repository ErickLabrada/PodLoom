package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type ListUserPermissionsResponse struct {
	commonDtos.BaseResponse
	Data []GrantData
}
