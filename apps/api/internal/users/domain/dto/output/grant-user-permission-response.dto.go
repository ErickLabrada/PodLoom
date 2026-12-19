package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type GrantUserPermissionResponse struct {
	commonDtos.BaseResponse
	Data []GrantData
}
