package auth

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type LoginResponse struct {
	commonDtos.BaseResponse
	Data LoginData
}

type LoginData struct {
	AccessToken        string
	UserID             string
	Username           string
	Roles              []string
	Permissions        []string
	ProfilePictureUrl  string
	MustChangePassword bool
}
