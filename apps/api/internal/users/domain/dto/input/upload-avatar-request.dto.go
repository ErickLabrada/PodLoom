package users

import "io"

type UploadAvatarRequest struct {
	UserID string
	File   io.Reader
	Size   int64
}
