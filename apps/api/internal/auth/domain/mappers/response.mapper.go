package auth

import (
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/output"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
)

func ToLoginResponse(success bool, msg string, accessToken string, userID string, username string, roles []string) output.LoginResponse {
	return output.LoginResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data: output.LoginData{
			AccessToken: accessToken,
			UserID:      userID,
			Username:    username,
			Roles:       roles,
		},
	}
}

func ToRefreshResponse(success bool, msg string, accessToken string, userID string, username string, roles []string) output.RefreshResponse {
	return output.RefreshResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data: output.RefreshData{
			AccessToken: accessToken,
			UserID:      userID,
			Username:    username,
			Roles:       roles,
		},
	}
}

func ToLogoutResponse(success bool, msg string) output.LogoutResponse {
	return output.LogoutResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
	}
}
