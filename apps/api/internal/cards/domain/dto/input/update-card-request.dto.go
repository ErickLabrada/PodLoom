package cards

// Only the fields sent change. "" (or 0 for Estimate) clears the optional ones.
type UpdateCardRequest struct {
	ProjectID   string
	ActorID     string
	ID          string
	Title       *string
	Description *string
	Category    *string
	Type        *string
	Priority    *string
	DueDate     *string
	Estimate    *float64
	Labels      *[]string
	AssigneeIDs *[]string
	BlockedByID *string
}
