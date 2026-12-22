package cards

// Kind is architecture or prototype.
type AddCardDocumentLinkRequest struct {
	ProjectID string
	ActorID   string
	CardID    string
	Kind      string
	Title     string
	Url       string
}
