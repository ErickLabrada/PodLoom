package auth

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

type AuthRepository interface {
	GetUser(ctx context.Context, username string) (*dtos.UserDto, error)
}
