package roles

// Nil fields are left as they are.
type UpdateRoleRequest struct {
	ID          string
	Name        *string
	Description *string
}
