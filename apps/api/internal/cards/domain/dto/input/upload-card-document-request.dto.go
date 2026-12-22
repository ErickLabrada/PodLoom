package cards

import "io"

type UploadCardDocumentRequest struct {
	ProjectID string
	ActorID   string
	CardID    string
	Kind      string
	FileName  string
	File      io.Reader
	Size      int64
}
