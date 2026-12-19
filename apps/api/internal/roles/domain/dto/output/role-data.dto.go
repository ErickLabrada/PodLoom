package roles

type PermissionData struct {
	ID          string
	Name        string
	Description string
}

type RoleData struct {
	ID          string
	Name        string
	Description string
	System      bool
	UserCount   int
	Permissions []PermissionData
}

type DeletedRoleData struct {
	AffectedUsers int
}
