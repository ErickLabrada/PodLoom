package auth

type UserDto struct {
	ID                 string
	Username           string
	Email              string
	Password           string
	Names              string
	LastNames          string
	ProfilePictureKey  string
	MustChangePassword bool
	Roles              []Role
	Permissions        []Permission
}
