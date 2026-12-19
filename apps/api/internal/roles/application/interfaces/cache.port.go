package roles

import "context"

// The role and user access caches the auth module keeps. Implemented by the
// auth module's cache adapter.
type CacheRepository interface {
	DeleteRole(ctx context.Context, id string) error
	DeleteUserAccess(ctx context.Context, userID string) error
}
