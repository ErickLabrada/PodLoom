package roles

type CreateRoleRequest struct {
	Name          string
	Description   string
	PermissionIDs []string
}
