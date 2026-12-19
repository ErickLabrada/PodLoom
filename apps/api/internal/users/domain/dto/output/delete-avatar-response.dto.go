package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type DeleteAvatarResponse struct {
	commonDtos.BaseResponse
	Data UserData
}
