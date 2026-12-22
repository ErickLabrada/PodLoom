package users

import (
	"context"
	"time"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/users/domain/dto"
)

// Missing users come back as pgx.ErrNoRows; duplicate emails or usernames as
// the database's unique violation (*pgconn.PgError, code 23505).
type UsersRepository interface {
	ListUsers(ctx context.Context, limit int, offset int) ([]dtos.UserDto, int, error)
	GetUser(ctx context.Context, id string) (*dtos.UserDto, error)
	CreateUser(ctx context.Context, user dtos.UserDto) (*dtos.UserDto, error)
	UpdateUser(ctx context.Context, user dtos.UserDto) (*dtos.UserDto, error)
	// Soft delete. Refused with pgx.ErrNoRows while the user manages a project.
	DeleteUser(ctx context.Context, id string) error
	ManagesProjects(ctx context.Context, id string) (bool, error)
	SetPassword(ctx context.Context, id string, hash string, mustChange bool) error
	SetProfilePictureKey(ctx context.Context, id string, key string) error
	SetUserRoles(ctx context.Context, id string, roleIDs []string) error
	// Returns the roles among the given ids that exist, sorted by name.
	FindRoles(ctx context.Context, ids []string) ([]dtos.RoleRefDto, error)
	PermissionExists(ctx context.Context, id string) (bool, error)
	// Unexpired grants only, sorted by permission name.
	ListGrants(ctx context.Context, userID string) ([]dtos.GrantDto, error)
	// Grants the permission, or moves the expiry of an existing grant.
	UpsertGrant(ctx context.Context, userID, permissionID string, expiresAt time.Time) error
	DeleteGrant(ctx context.Context, userID, permissionID string) error
}
