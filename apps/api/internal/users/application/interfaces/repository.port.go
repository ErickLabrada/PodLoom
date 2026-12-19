package users

import (
	"context"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
)

// Missing users come back as pgx.ErrNoRows; duplicate emails or usernames as
// the database's unique violation (*pgconn.PgError, code 23505).
type UsersRepository interface {
	ListUsers(ctx context.Context, limit int, offset int) ([]dtos.UserDto, int, error)
	GetUser(ctx context.Context, id string) (*dtos.UserDto, error)
	CreateUser(ctx context.Context, user dtos.UserDto) (*dtos.UserDto, error)
	UpdateUser(ctx context.Context, user dtos.UserDto) (*dtos.UserDto, error)
	DeleteUser(ctx context.Context, id string) error
	SetPassword(ctx context.Context, id string, hash string, mustChange bool) error
	SetProfilePictureKey(ctx context.Context, id string, key string) error
}
