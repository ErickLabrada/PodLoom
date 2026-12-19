package common

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func staticServer(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "avatars", "u1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "avatars", "u1", "a.png"), []byte("\x89PNG\r\n\x1a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	return http.StripPrefix("/static/", StaticHandler(dir))
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestStaticServesStoredFiles(t *testing.T) {
	rec := get(staticServer(t), "/static/avatars/u1/a.png")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff header")
	}
}

func TestStaticDoesNotListDirectories(t *testing.T) {
	h := staticServer(t)
	for _, path := range []string{"/static/", "/static/avatars/", "/static/avatars/u1/"} {
		if rec := get(h, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", path, rec.Code)
		}
	}
}

func TestStaticStaysInsideItsDirectory(t *testing.T) {
	h := staticServer(t)
	for _, path := range []string{"/static/../secret.txt", "/static/%2e%2e/secret.txt", "/static/avatars/../../secret.txt"} {
		rec := get(h, path)
		if rec.Code == http.StatusOK && rec.Body.String() == "secret" {
			t.Errorf("%s leaked a file outside the storage directory", path)
		}
	}
}
