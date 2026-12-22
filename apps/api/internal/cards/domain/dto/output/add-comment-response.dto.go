package cards

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type AddCommentResponse struct {
	commonDtos.BaseResponse
	Data CardDetailData
}
