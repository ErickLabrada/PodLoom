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
	Roles              []string
	MustChangePassword bool
	CreatedAt          time.Time
}
