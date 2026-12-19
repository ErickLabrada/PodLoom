package users

import "time"

type RoleRefDto struct {
	ID   string
	Name string
}

// A permission granted to the user directly, until ExpiresAt.
type GrantDto struct {
	PermissionID string
	Name         string
	ExpiresAt    time.Time
}
