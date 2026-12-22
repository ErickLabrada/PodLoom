package reviews

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type FinishReviewResponse struct {
	commonDtos.BaseResponse
	Data ReviewDetailData
}
