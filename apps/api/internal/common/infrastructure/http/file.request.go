package common

import (
	"errors"
	"mime/multipart"
	"net/http"
	"time"

	service "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application"
)

const (
	// Room for the multipart headers around the file.
	maxDocumentBodyBytes = service.MaxDocumentBytes + 64<<10
	// Bigger uploads wait on disk instead of in memory.
	maxUploadMemoryBytes = 1 << 20
	// Files may take longer than the server's usual timeouts.
	fileTimeout = 55 * time.Second
)

var ErrExpectedFile = errors.New("expected a multipart form with a file field")

// ReadDocument reads the "file" field of an upload. Call done afterwards.
func ReadDocument(w http.ResponseWriter, r *http.Request) (file multipart.File, header *multipart.FileHeader, done func(), err error) {
	AllowSlowTransfer(w)
	r.Body = http.MaxBytesReader(w, r.Body, maxDocumentBodyBytes)
	if err := r.ParseMultipartForm(maxUploadMemoryBytes); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, nil, nil, service.ErrFileTooLarge
		}
		return nil, nil, nil, ErrExpectedFile
	}
	file, header, err = r.FormFile("file")
	if err != nil {
		_ = r.MultipartForm.RemoveAll()
		return nil, nil, nil, ErrExpectedFile
	}
	return file, header, func() {
		_ = file.Close()
		_ = r.MultipartForm.RemoveAll()
	}, nil
}

func AllowSlowTransfer(w http.ResponseWriter) {
	deadline := time.Now().Add(fileTimeout)
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(deadline)
	_ = controller.SetWriteDeadline(deadline)
}
