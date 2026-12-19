package roles

// System marks the Admin role, which can't be renamed, deleted or have its
// permissions changed.
type RoleDto struct {
	ID          string
	Name        string
	Description string
	System      bool
	UserCount   int
	Permissions []PermissionDto
}

type DeletedRoleDto struct {
	AffectedUsers int
}
