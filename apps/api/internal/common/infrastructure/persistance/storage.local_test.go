package common

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	interfaces "github.com/ErickLabrada/PodLoom/apps/api/internal/common/application/interfaces"
)

func newLocal(t *testing.T) (*LocalStorageRepository, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "storage")
	s, err := NewLocalStorageRepository(dir)
	if err != nil {
		t.Fatalf("new local storage: %v", err)
	}
	return s, dir
}

func TestLocalStoragePutWritesTheFile(t *testing.T) {
	s, dir := newLocal(t)

	err := s.Put(context.Background(), "avatars/u1/a.png", strings.NewReader("png-bytes"), 9, "image/png")
	if err != nil {
		t.Fatalf("put: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "avatars", "u1", "a.png"))
	if err != nil || string(got) != "png-bytes" {
		t.Fatalf("file = %q, %v", got, err)
	}
}

func TestLocalStorageDeleteRemovesTheFileAndIgnoresMissing(t *testing.T) {
	s, dir := newLocal(t)
	ctx := context.Background()
	_ = s.Put(ctx, "avatars/u1/a.png", strings.NewReader("x"), 1, "image/png")

	if err := s.Delete(ctx, "avatars/u1/a.png"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "avatars", "u1", "a.png")); !os.IsNotExist(err) {
		t.Fatalf("file still there: %v", err)
	}
	if err := s.Delete(ctx, "avatars/u1/a.png"); err != nil {
		t.Fatalf("deleting a missing file should not fail: %v", err)
	}
}

func TestLocalStorageGetReadsTheFile(t *testing.T) {
	s, _ := newLocal(t)
	ctx := context.Background()
	_ = s.Put(ctx, "avatars/u1/a.png", strings.NewReader("png-bytes"), 9, "image/png")

	body, err := s.Get(ctx, "avatars/u1/a.png")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer body.Close()
	if got, err := io.ReadAll(body); err != nil || string(got) != "png-bytes" {
		t.Fatalf("body = %q, %v", got, err)
	}
}

func TestLocalStorageGetMissingFile(t *testing.T) {
	s, _ := newLocal(t)
	ctx := context.Background()
	_ = s.Put(ctx, "avatars/u1/a.png", strings.NewReader("x"), 1, "image/png")

	for _, key := range []string{"avatars/u1/b.png", "avatars/u1"} {
		if _, err := s.Get(ctx, key); !errors.Is(err, interfaces.ErrObjectNotFound) {
			t.Errorf("%q: err = %v, want ErrObjectNotFound", key, err)
		}
	}
}

func TestLocalStorageRejectsUnsafeKeys(t *testing.T) {
	s, dir := newLocal(t)
	ctx := context.Background()

	for _, key := range []string{"", "../escape.png", "avatars/../../escape.png", "/etc/passwd", `avatars\..\x.png`, "avatars//x.png", "avatars/./x.png", "avatars/x.png?"} {
		err := s.Put(ctx, key, strings.NewReader("x"), 1, "image/png")
		if !errors.Is(err, interfaces.ErrInvalidStorageKey) {
			t.Errorf("put %q: err = %v, want ErrInvalidStorageKey", key, err)
		}
		if err := s.Delete(ctx, key); !errors.Is(err, interfaces.ErrInvalidStorageKey) {
			t.Errorf("delete %q: err = %v, want ErrInvalidStorageKey", key, err)
		}
		if _, err := s.Get(ctx, key); !errors.Is(err, interfaces.ErrInvalidStorageKey) {
			t.Errorf("get %q: err = %v, want ErrInvalidStorageKey", key, err)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "escape.png")); !os.IsNotExist(err) {
		t.Fatal("a file escaped the storage directory")
	}
}
