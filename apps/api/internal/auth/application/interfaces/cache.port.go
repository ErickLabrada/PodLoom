package auth

import (
	"context"
	"time"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/auth/domain/dto"
)

type CacheRepository interface {
	RevokeToken(ctx context.Context, jti string, ttl time.Duration) (bool, error)
	IsTokenRevoked(ctx context.Context, jti string) (bool, error)
	SetUserAccess(ctx context.Context, access dtos.UserAccessDto, ttl time.Duration) error
	GetUserAccess(ctx context.Context, userID string) (*dtos.UserAccessDto, bool, error)
	DeleteUserAccess(ctx context.Context, userID string) error
	SetRole(ctx context.Context, role dtos.Role) error
	GetRole(ctx context.Context, id string) (*dtos.Role, bool, error)
	DeleteRole(ctx context.Context, id string) error
}
