package projects

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type UploadDocumentResponse struct {
	commonDtos.BaseResponse
	Data ProjectData
}
