package auth

import (
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/output"
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
)

func ToLoginResponse(success bool, msg string, tokens dtos.AuthTokensDto) output.LoginResponse {
	return output.LoginResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data: output.LoginData{
			AccessToken:        tokens.AccessToken,
			UserID:             tokens.UserID,
			Username:           tokens.Username,
			Roles:              tokens.Roles,
			Permissions:        tokens.Permissions,
			ProfilePictureUrl:  tokens.ProfilePictureUrl,
			MustChangePassword: tokens.MustChangePassword,
		},
	}
}

func ToRefreshResponse(success bool, msg string, tokens dtos.AuthTokensDto) output.RefreshResponse {
	return output.RefreshResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data: output.RefreshData{
			AccessToken:        tokens.AccessToken,
			UserID:             tokens.UserID,
			Username:           tokens.Username,
			Roles:              tokens.Roles,
			Permissions:        tokens.Permissions,
			ProfilePictureUrl:  tokens.ProfilePictureUrl,
			MustChangePassword: tokens.MustChangePassword,
		},
	}
}

func ToGenerateApiKeyResponse(success bool, msg string, apiKey string) output.GenerateApiKeyResponse {
	return output.GenerateApiKeyResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
		Data:         output.GenerateApiKeyData{ApiKey: apiKey},
	}
}

func ToDeleteApiKeyResponse(success bool, msg string) output.DeleteApiKeyResponse {
	return output.DeleteApiKeyResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
	}
}

func ToLogoutResponse(success bool, msg string) output.LogoutResponse {
	return output.LogoutResponse{
		BaseResponse: commonMappers.ToBaseResponse(success, msg),
	}
}
