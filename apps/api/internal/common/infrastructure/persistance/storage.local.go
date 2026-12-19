package common

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
)

// LocalStorageRepository keeps files on the API server's disk; the API
// serves them under /static/. Used when no S3 storage is configured.
type LocalStorageRepository struct {
	dir     string
	baseURL string
}

func NewLocalStorageRepository(dir string, publicBaseURL string) (*LocalStorageRepository, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("creating storage dir: %w", err)
	}
	return &LocalStorageRepository{dir: abs, baseURL: strings.TrimRight(publicBaseURL, "/")}, nil
}

func (r *LocalStorageRepository) Dir() string {
	return r.dir
}

func (r *LocalStorageRepository) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	target, err := r.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := io.Copy(tmp, body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

func (r *LocalStorageRepository) Delete(ctx context.Context, key string) error {
	target, err := r.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (r *LocalStorageRepository) URL(key string) string {
	if key == "" {
		return ""
	}
	return r.baseURL + "/static/" + key
}

func (r *LocalStorageRepository) path(key string) (string, error) {
	if err := interfaces.ValidateStorageKey(key); err != nil {
		return "", err
	}
	target := filepath.Join(r.dir, filepath.FromSlash(key))
	if !strings.HasPrefix(target, r.dir+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q", interfaces.ErrInvalidStorageKey, key)
	}
	return target, nil
}
