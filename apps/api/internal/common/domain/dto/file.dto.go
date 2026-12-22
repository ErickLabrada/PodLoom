package common

import "io"

// A stored file on its way to the client. Whoever gets it closes the body.
type FileDto struct {
	Body        io.ReadCloser
	Name        string
	ContentType string
	Size        int64
}
