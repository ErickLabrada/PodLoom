package projects

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type SetProjectMembersResponse struct {
	commonDtos.BaseResponse
	Data ProjectData
}
