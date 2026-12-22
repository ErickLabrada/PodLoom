package projects

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type DeleteDocumentResponse struct {
	commonDtos.BaseResponse
	Data ProjectData
}
