package common

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"

	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/dto"
)

// WriteFile streams a private file and closes it. A named file is sent as a
// download.
func WriteFile(w http.ResponseWriter, file *dtos.FileDto) {
	defer file.Body.Close()

	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	if file.Size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))
	}
	if file.Name != "" {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	}
	if _, err := io.Copy(w, file.Body); err != nil {
		fmt.Println("sending file:", err)
	}
}
