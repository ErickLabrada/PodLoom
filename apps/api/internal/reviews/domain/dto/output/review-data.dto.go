package reviews

import "time"

// Result is passed or failed once Status is done.
type ReviewData struct {
	ID            string
	ProjectID     string
	ProjectTitle  string
	Card          CardRefData
	Reviewer      PersonData
	RequestedBy   PersonData
	Status        string
	Result        string
	QuestionCount int
	AnsweredCount int
	CreatedAt     time.Time
	CompletedAt   *time.Time
}

type ReviewDetailData struct {
	ReviewData
	Feedback  string
	Sections  []SectionData
	CanReview bool
}

type SectionData struct {
	Title     string
	Questions []QuestionData
}

// Answer is comply, not_comply, not_applicable or "" (not answered yet).
type QuestionData struct {
	ID       string
	Text     string
	Answer   string
	Feedback string
}

type CardRefData struct {
	ID       string
	PublicID string
	Title    string
	Column   string
}

type PersonData struct {
	ID                string
	Username          string
	Names             string
	LastNames         string
	ProfilePictureUrl string
}
