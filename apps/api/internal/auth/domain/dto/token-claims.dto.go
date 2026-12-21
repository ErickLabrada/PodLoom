package auth

import "time"

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
	ApiKeyType       = "api_key"
)

// For an API key, ID is the key's id and ExpiresAt is zero.
type TokenClaimsDto struct {
	UserID    string
	Username  string
	ID        string
	Type      string
	ExpiresAt time.Time
}
