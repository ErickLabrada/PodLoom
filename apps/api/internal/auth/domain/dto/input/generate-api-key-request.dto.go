package auth

// UserID comes from the access token's claims, never from the body.
type GenerateApiKeyRequest struct {
	UserID   string
	Password string
}
