package common

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"
)

var (
	ErrInvalidStorageKey = errors.New("invalid storage key")
	ErrObjectNotFound    = errors.New("stored file not found")
)

// Keys are relative, slash-separated paths such as avatars/<user>/<file>.png.
// Stored files are private: they have no public address, and modules serve
// them only after checking who is asking.
type StorageRepository interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Delete(ctx context.Context, key string) error
	// The caller closes the body. A missing file is ErrObjectNotFound.
	Get(ctx context.Context, key string) (io.ReadCloser, error)
}

var storageKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9][A-Za-z0-9._-]*)*$`)

// ValidateStorageKey rejects keys that could escape the storage root or are
// not plain relative paths.
func ValidateStorageKey(key string) error {
	if !storageKeyPattern.MatchString(key) || path.Clean(key) != key {
		return fmt.Errorf("%w: %q", ErrInvalidStorageKey, key)
	}
	for _, segment := range strings.Split(key, "/") {
		if segment == "." || segment == ".." {
			return fmt.Errorf("%w: %q", ErrInvalidStorageKey, key)
		}
	}
	return nil
}
