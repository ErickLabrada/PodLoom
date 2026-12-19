package auth

// Filled by the handler from the refresh_token cookie (optional); the access
// token's claims come from RequireAuth.
type LogoutRequest struct {
	RefreshToken string
}
