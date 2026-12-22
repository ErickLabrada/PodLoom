package cards

import "time"

// Action is created, updated, moved, added, removed, completed or reopened;
// Field says which part of the card (title, commit, subtask...).
type ActivityDto struct {
	Actor     PersonDto
	Action    string
	Field     string
	From      string
	To        string
	CreatedAt time.Time
}
