package users

import "context"

// The cached access (roles and permissions) the auth module keeps per user.
// Implemented by the auth module's cache adapter.
type CacheRepository interface {
	DeleteUserAccess(ctx context.Context, userID string) error
}
