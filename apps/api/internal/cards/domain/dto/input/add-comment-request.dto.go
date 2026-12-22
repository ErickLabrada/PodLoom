package cards

type AddCommentRequest struct {
	ProjectID string
	ActorID   string
	CardID    string
	Body      string
}
