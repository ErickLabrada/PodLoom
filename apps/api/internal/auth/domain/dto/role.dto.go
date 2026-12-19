package auth

type Role struct {
	ID          string
	Name        string
	Permissions []Permission
}
