package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type ListUsersResponse struct {
	commonDtos.BaseResponse
	Data ListUsersData
}

type ListUsersData struct {
	Users  []UserData
	Total  int
	Limit  int
	Offset int
}
