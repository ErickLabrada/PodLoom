package reviews

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type ListReviewsResponse struct {
	commonDtos.BaseResponse
	Data []ReviewData
}
