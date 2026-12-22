package cards

import "time"

type CommentDto struct {
	ID        string
	Body      string
	Author    PersonDto
	CreatedAt time.Time
	CanDelete bool
}
