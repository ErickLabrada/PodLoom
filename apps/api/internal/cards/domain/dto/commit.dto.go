package cards

import "time"

type CommitDto struct {
	ID        string
	Url       string
	CreatedBy PersonDto
	CreatedAt time.Time
}
