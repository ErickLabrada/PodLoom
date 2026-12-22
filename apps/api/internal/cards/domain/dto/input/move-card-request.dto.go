package cards

// Index is the place in the column, from 0, without counting the card itself.
type MoveCardRequest struct {
	ProjectID string
	ActorID   string
	ID        string
	Column    string
	Index     int
}
