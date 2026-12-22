package projects

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type CreateProjectResponse struct {
	commonDtos.BaseResponse
	Data ProjectData
}
