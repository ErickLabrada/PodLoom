package auth

import (
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/output"
)

func ToLoginResponse(success bool, msg string, accessToken string, username string) output.LoginResponse {
	return output.LoginResponse{
		Success: success,
		Msg:     msg,
		Data: output.LoginData{
			AccessToken: accessToken,
			Username:    username,
		},
	}
}
