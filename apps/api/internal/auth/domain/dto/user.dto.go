package auth

type UserDto struct {
	ID                string
	Username          string
	Email             string
	Password          string
	Names             string
	LastNames         string
	ProfilePictureUrl string
	Roles             []Role
	Permissions       []Permission
}
