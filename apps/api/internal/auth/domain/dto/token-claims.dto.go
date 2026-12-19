package auth

import "time"

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

type TokenClaimsDto struct {
	UserID    string
	Username  string
	ID        string
	Type      string
	ExpiresAt time.Time
}
