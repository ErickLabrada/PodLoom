package cards

import "time"

const (
	ColumnBacklog   = "backlog"
	ColumnInProcess = "in_process"
	ColumnDone      = "done"
	ColumnQA        = "qa"
	ColumnApproved  = "approved"

	ReviewPending    = "pending"
	ReviewInProgress = "in_progress"
	ReviewPassed     = "passed"
	ReviewFailed     = "failed"

	KindArchitecture = "architecture"
	KindPrototype    = "prototype"
)

// The lists after Subtasks count are only loaded for a single card. The Can
// fields are filled by the service for whoever is asking.
type CardDto struct {
	ID        string
	ProjectID string
	PublicID  string
	Column    string
	CardFieldsDto
	CreatedBy    PersonDto
	Assignees    []PersonDto
	BlockedBy    *CardRefDto
	CommitCount  int
	CommentCount int
	SubtaskCount int
	SubtasksDone int
	CreatedAt    time.Time
	UpdatedAt    time.Time
	// State of the latest review, "" without one.
	ReviewState string

	Commits   []CommitDto
	Comments  []CommentDto
	Subtasks  []SubtaskDto
	Documents []DocumentDto
	// Newest first.
	Activity []ActivityDto
	Reviews  []CardReviewDto

	CanEdit    bool
	CanMove    bool
	CanCommit  bool
	CanComment bool

	CanRequestReview bool
}

// What managers write. AssigneeIDs and BlockedByID are only used to save.
type CardFieldsDto struct {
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

type CardRefDto struct {
	ID       string
	PublicID string
	Title    string
	Column   string
}

type BoardDto struct {
	Cards   []CardDto
	CanEdit bool
	CanMove bool
}

func (c CardDto) InReview() bool {
	return c.ReviewState == ReviewPending || c.ReviewState == ReviewInProgress
}

func (c CardDto) AssignedTo(userID string) bool {
	for _, a := range c.Assignees {
		if a.ID == userID {
			return true
		}
	}
	return false
}
