package cards

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type DeleteCommitResponse struct {
	commonDtos.BaseResponse
	Data CardDetailData
}
