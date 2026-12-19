package auth

import "time"

type AuthTokensDto struct {
	UserID           string
	Username         string
	Roles            []string
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}
