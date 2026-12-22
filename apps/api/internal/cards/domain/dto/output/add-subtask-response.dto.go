package cards

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type AddSubtaskResponse struct {
	commonDtos.BaseResponse
	Data CardDetailData
}
