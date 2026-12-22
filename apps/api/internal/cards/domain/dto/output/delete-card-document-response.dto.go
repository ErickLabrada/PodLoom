package cards

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type DeleteCardDocumentResponse struct {
	commonDtos.BaseResponse
	Data CardDetailData
}
