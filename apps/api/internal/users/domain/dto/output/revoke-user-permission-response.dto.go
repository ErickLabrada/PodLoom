package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type RevokeUserPermissionResponse struct {
	commonDtos.BaseResponse
	Data []GrantData
}
