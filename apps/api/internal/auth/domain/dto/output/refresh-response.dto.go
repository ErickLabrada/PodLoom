package auth

import (
	commonDtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

type RefreshResponse struct {
	commonDtos.BaseResponse
	Data RefreshData
}

type RefreshData struct {
	AccessToken        string
	UserID             string
	Username           string
	Roles              []string
	Permissions        []string
	ProfilePictureUrl  string
	MustChangePassword bool
}
