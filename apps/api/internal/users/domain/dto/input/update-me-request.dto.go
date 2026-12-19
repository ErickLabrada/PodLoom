package users

// Nil fields are left unchanged.
type UpdateMeRequest struct {
	UserID    string
	Username  *string
	Names     *string
	LastNames *string
}
