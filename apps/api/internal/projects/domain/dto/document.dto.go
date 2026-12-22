package projects

import "time"

// Either a link or a stored file (StorageKey set). The service fills a
// file's Url with the API path that downloads it.
type DocumentDto struct {
	ID          string
	Title       string
	Url         string
	StorageKey  string
	FileName    string
	ContentType string
	Size        int64
	CreatedAt   time.Time
}
