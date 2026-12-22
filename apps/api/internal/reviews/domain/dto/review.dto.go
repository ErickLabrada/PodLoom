package reviews

import "time"

const (
	StatusPending    = "pending"
	StatusInProgress = "in_progress"
	StatusDone       = "done"

	ResultPassed = "passed"
	ResultFailed = "failed"

	AnswerComply        = "comply"
	AnswerNotComply     = "not_comply"
	AnswerNotApplicable = "not_applicable"
)

// Result is "" until the review is done. Questions are only loaded for a
// single review. CanReview is filled by the service for whoever is asking.
type ReviewDto struct {
	ID            string
	ProjectID     string
	ProjectTitle  string
	Card          CardRefDto
	Reviewer      PersonDto
	RequestedBy   PersonDto
	Status        string
	Result        string
	Feedback      string
	QuestionCount int
	AnsweredCount int
	CreatedAt     time.Time
	CompletedAt   *time.Time
	Questions     []QuestionDto
	CanReview     bool
}

type NewReviewDto struct {
	ProjectID        string
	CardID           string
	ReviewerID       string
	ReviewerUsername string
	RequestedBy      string
}

type CardRefDto struct {
	ID       string
	PublicID string
	Title    string
	Column   string
}
