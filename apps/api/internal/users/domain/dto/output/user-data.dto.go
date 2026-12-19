package users

import "time"

// The public shape of a user in every users response. Never add the password.
type UserData struct {
	ID                 string
	Username           string
	Email              string
	Names              string
	LastNames          string
	ProfilePictureUrl  string
	Roles              []RoleData
	Permissions        []GrantData
	MustChangePassword bool
	CreatedAt          time.Time
}

type RoleData struct {
	ID   string
	Name string
}

type GrantData struct {
	PermissionID string
	Name         string
	ExpiresAt    time.Time
}
