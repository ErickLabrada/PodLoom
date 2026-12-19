package auth

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
	input "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto/input"
)

type AuthInterface interface {
	Login(ctx context.Context, req input.LoginRequest) (*dtos.AuthTokensDto, error)
	Refresh(ctx context.Context, req input.RefreshRequest) (*dtos.AuthTokensDto, error)
	Logout(ctx context.Context, access dtos.TokenClaimsDto, req input.LogoutRequest) error
	ValidateAccessToken(ctx context.Context, token string) (*dtos.TokenClaimsDto, error)
	HasPermissions(ctx context.Context, userID string, permissions ...string) (bool, error)
	MustChangePassword(ctx context.Context, userID string) (bool, error)
}
