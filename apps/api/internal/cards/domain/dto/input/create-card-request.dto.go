package cards

// Type and Priority default to task and medium. DueDate is YYYY-MM-DD, Estimate is in hours.
type CreateCardRequest struct {
	ProjectID   string
	ActorID     string
	Title       string
	Description string
	Category    string
	Type        string
	Priority    string
	DueDate     string
	Estimate    float64
	Labels      []string
	AssigneeIDs []string
	BlockedByID string
}
