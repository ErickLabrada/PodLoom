package users

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type CreateUserResponse struct {
	commonDtos.BaseResponse
	Data CreateUserData
}

// Password is shown to the admin once and never again.
type CreateUserData struct {
	User     UserData
	Password string
}
