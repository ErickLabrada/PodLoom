package common

import (
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

func ToBaseResponse(success bool, msg string) dtos.BaseResponse {
	return dtos.BaseResponse{
		Success: success,
		Msg:     msg,
	}
}
