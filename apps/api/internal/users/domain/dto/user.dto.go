package users

import "time"

// Password is the bcrypt hash. ProfilePictureUrl is filled by the service
// from ProfilePictureKey.
type UserDto struct {
	ID                 string
	Username           string
	Email              string
	Password           string
	Names              string
	LastNames          string
	ProfilePictureKey  string
	ProfilePictureUrl  string
	MustChangePassword bool
	Roles              []RoleRefDto
	Permissions        []GrantDto
	CreatedAt          time.Time
}
