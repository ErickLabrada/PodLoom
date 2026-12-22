package reviews

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type AnswerQuestionResponse struct {
	commonDtos.BaseResponse
	Data ReviewDetailData
}
