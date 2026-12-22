package projects

import "time"

// The manager is not among the members. CanEdit and CanAdmin are filled by
// the service for whoever is asking.
type ProjectDto struct {
	ID          string
	Title       string
	Description string
	Manager     PersonDto
	Members     []PersonDto
	Documents   []DocumentDto
	CanEdit     bool
	CanAdmin    bool
	CreatedAt   time.Time
}

type NewProjectDto struct {
	Title       string
	Description string
	ManagerID   string
	MemberIDs   []string
}

// Involves reports whether the user manages the project or is a member.
func (p ProjectDto) Involves(userID string) bool {
	if p.Manager.ID == userID {
		return true
	}
	for _, m := range p.Members {
		if m.ID == userID {
			return true
		}
	}
	return false
}
