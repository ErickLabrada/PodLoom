package projects

import "io"

type UploadDocumentRequest struct {
	ProjectID string
	ActorID   string
	FileName  string
	File      io.Reader
	Size      int64
}
