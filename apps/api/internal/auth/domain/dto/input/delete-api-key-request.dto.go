package auth

// UserID comes from the access token's claims, never from the body.
type DeleteApiKeyRequest struct {
	UserID   string
	Password string
}
