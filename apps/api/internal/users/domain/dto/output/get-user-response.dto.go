package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type GetUserResponse struct {
	commonDtos.BaseResponse
	Data UserData
}
