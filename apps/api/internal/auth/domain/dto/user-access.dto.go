package auth

// Roles holds role ids; their permissions are cached separately per role.
type UserAccessDto struct {
	UserID      string
	Roles       []string
	Permissions []Permission
	// Set for an account still on the temporary password an admin gave it.
	MustChangePassword bool
}
