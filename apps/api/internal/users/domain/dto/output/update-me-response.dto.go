package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type UpdateMeResponse struct {
	commonDtos.BaseResponse
	Data UserData
}
