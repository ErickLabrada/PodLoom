package auth

// Filled by the handler from the refresh_token cookie.
type RefreshRequest struct {
	RefreshToken string
}
