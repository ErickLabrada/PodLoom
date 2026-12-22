package cards

import "time"

type BoardData struct {
	Cards   []CardData
	CanEdit bool
	CanMove bool
}

type CardData struct {
	ID           string
	PublicID     string
	Column       string
	Title        string
	Category     string
	Type         string
	Priority     string
	DueDate      string
	Estimate     float64
	Labels       []string
	Assignees    []PersonData
	BlockedBy    *CardRefData
	CommitCount  int
	CommentCount int
	SubtaskCount int
	SubtasksDone int
	ReviewState  string
}

// The Can fields say what the caller may do with the card.
type CardDetailData struct {
	CardData
	Description string
	CreatedBy   PersonData
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Commits     []CommitData
	Comments    []CommentData
	Subtasks    []SubtaskData
	Documents   []DocumentData
	Activity    []ActivityData
	Reviews     []CardReviewData
	CanEdit     bool
	CanMove     bool
	CanCommit   bool
	CanComment  bool

	CanRequestReview bool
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

type CommitData struct {
	ID        string
	Url       string
	CreatedBy PersonData
	CreatedAt time.Time
}

type CommentData struct {
	ID        string
	Body      string
	Author    PersonData
	CreatedAt time.Time
	CanDelete bool
}

type SubtaskData struct {
	ID    string
	Title string
	Done  bool
}

// For an uploaded file, Url is the API path that downloads it.
type DocumentData struct {
	ID     string
	Kind   string
	Title  string
	Url    string
	IsFile bool
	Size   int64
}

// State is pending, in_progress, passed or failed.
type CardReviewData struct {
	ID        string
	State     string
	Reviewer  PersonData
	Feedback  string
	CreatedAt time.Time
}

type ActivityData struct {
	Actor     PersonData
	Action    string
	Field     string
	From      string
	To        string
	CreatedAt time.Time
}
