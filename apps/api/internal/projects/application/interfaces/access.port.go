package projects

import "context"

// Implemented by the auth module's service.
type AccessChecker interface {
	HasPermissions(ctx context.Context, userID string, permissions ...string) (bool, error)
}
