package auth

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*dtos.UserDto, error)
	GetUser(ctx context.Context, id string) (*dtos.UserDto, error)
	GetRole(ctx context.Context, id string) (*dtos.Role, error)
	CreateApiKey(ctx context.Context, userID, hashedKey string) error
	DeactivateApiKey(ctx context.Context, userID string) (bool, error)
	UseApiKey(ctx context.Context, hashedKey string) (*dtos.ApiKeyDto, error)
}
