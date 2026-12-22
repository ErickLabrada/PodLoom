package projects

import "time"

// CanEdit and CanAdmin say what the caller may do with the project.
type ProjectData struct {
	ID          string
	Title       string
	Description string
	Manager     PersonData
	Members     []PersonData
	Documents   []DocumentData
	CanEdit     bool
	CanAdmin    bool
	CreatedAt   time.Time
}

type PersonData struct {
	ID                string
	Username          string
	Names             string
	LastNames         string
	ProfilePictureUrl string
	CanManage         bool
}

// For an uploaded file, Url is the API path that downloads it.
type DocumentData struct {
	ID        string
	Title     string
	Url       string
	IsFile    bool
	Size      int64
	CreatedAt time.Time
}
