package users

type ChangePasswordRequest struct {
	UserID          string
	CurrentPassword string
	NewPassword     string
}
