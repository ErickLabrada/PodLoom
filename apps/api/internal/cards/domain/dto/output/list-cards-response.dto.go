package cards

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type ListCardsResponse struct {
	commonDtos.BaseResponse
	Data BoardData
}
