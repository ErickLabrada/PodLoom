package auth

import "time"

type AuthTokensDto struct {
	UserID             string
	Username           string
	Roles              []string
	Permissions        []string
	ProfilePictureUrl  string
	MustChangePassword bool
	AccessToken        string
	RefreshToken       string
	RefreshExpiresAt   time.Time
}
