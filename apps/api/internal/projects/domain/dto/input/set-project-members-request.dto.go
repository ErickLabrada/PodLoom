package projects

type SetProjectMembersRequest struct {
	ID        string
	ActorID   string
	MemberIDs []string
}
