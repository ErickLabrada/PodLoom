package users

type SetUserRolesRequest struct {
	ID      string
	ActorID string
	RoleIDs []string
}
