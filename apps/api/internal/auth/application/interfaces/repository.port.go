package auth

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*dtos.UserDto, error)
	GetUser(ctx context.Context, id string) (*dtos.UserDto, error)
	GetRole(ctx context.Context, id string) (*dtos.Role, error)
}
