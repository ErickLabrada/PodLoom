package users

import "time"

type GrantUserPermissionRequest struct {
	ID           string
	PermissionID string
	ExpiresAt    time.Time
}
