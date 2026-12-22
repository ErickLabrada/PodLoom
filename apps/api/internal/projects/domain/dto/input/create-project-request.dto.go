package projects

// Without a ManagerID the caller manages the project.
type CreateProjectRequest struct {
	ActorID     string
	Title       string
	Description string
	ManagerID   string
	MemberIDs   []string
}
