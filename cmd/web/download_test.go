package web_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"timterests/cmd/web"
	"timterests/internal/storage/storagetest"
)

func TestDownloadDocumentHandler(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)

	t.Run("serves paired .md file when given a .yaml key", func(t *testing.T) {
		dir := t.TempDir()

		mdContent := "# Test\n\nbody content"
		mdPath := filepath.Join(dir, "notes", "test.md")

		err := os.MkdirAll(filepath.Dir(mdPath), 0750)
		if err != nil {
			t.Fatalf("failed to create dir: %v", err)
		}

		err = os.WriteFile(mdPath, []byte(mdContent), 0600)
		if err != nil {
			t.Fatalf("failed to write md file: %v", err)
		}

		s := *storagetest.New(t, dir)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/download?key=notes/test.yaml", nil)
		addAuthCookie(req)

		rec := httptest.NewRecorder()

		web.DownloadDocumentHandler(rec, req, s, "notes/test.yaml", a)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		if ct := rec.Header().Get("Content-Type"); ct != "text/markdown" {
			t.Errorf("expected Content-Type text/markdown, got %q", ct)
		}

		if cd := rec.Header().Get("Content-Disposition"); cd == "" {
			t.Error("expected Content-Disposition header to be set")
		}
	})

	t.Run("returns 400 for missing key", func(t *testing.T) {
		s := *storagetest.New(t, t.TempDir())

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/download", nil)
		addAuthCookie(req)

		rec := httptest.NewRecorder()

		web.DownloadDocumentHandler(rec, req, s, "", a)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("returns 404 for a missing document", func(t *testing.T) {
		s := *storagetest.New(t, t.TempDir())

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/download?key=notes/gone.yaml", nil)
		addAuthCookie(req)

		rec := httptest.NewRecorder()

		web.DownloadDocumentHandler(rec, req, s, "notes/gone.yaml", a)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})

	t.Run("returns 401 for unauthenticated request", func(t *testing.T) {
		s := *storagetest.New(t, t.TempDir())

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/download?key=notes/test.yaml", nil)
		rec := httptest.NewRecorder()

		web.DownloadDocumentHandler(rec, req, s, "notes/test.yaml", a)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", rec.Code)
		}
	})
}
