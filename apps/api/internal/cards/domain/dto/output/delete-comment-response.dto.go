package cards

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type DeleteCommentResponse struct {
	commonDtos.BaseResponse
	Data CardDetailData
}
