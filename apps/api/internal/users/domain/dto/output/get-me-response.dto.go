package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type GetMeResponse struct {
	commonDtos.BaseResponse
	Data UserData
}
