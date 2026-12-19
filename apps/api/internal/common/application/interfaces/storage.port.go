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

var ErrInvalidStorageKey = errors.New("invalid storage key")

// Keys are relative, slash-separated paths such as avatars/<user>/<file>.png.
type StorageRepository interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Delete(ctx context.Context, key string) error
	URL(key string) string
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
