package cards

import "time"

// A summary; the reviews module has the questions and answers.
type CardReviewDto struct {
	ID        string
	State     string
	Reviewer  PersonDto
	Feedback  string
	CreatedAt time.Time
}
