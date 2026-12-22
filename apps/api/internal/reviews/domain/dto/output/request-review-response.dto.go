package reviews

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type RequestReviewResponse struct {
	commonDtos.BaseResponse
	Data ReviewDetailData
}
