package cards

type UpdateSubtaskRequest struct {
	ProjectID string
	ActorID   string
	CardID    string
	ID        string
	Title     *string
	Done      *bool
}
