package web_test

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"timterests/cmd/web"
	"timterests/internal/storage/storagetest"
)

// writeNoteFiles saves files, content by file name, in the notes folder under dir.
func writeNoteFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	err := os.MkdirAll(filepath.Join(dir, "notes"), 0750)
	if err != nil {
		t.Fatalf("failed to create dir: %v", err)
	}

	for name, content := range files {
		err = os.WriteFile(filepath.Join(dir, "notes", name), []byte(content), 0600)
		if err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}
}

// unzip returns the content of each file in archive by name.
func unzip(t *testing.T, archive []byte) map[string]string {
	t.Helper()

	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatalf("failed to read zip: %v", err)
	}

	files := map[string]string{}

	for _, entry := range reader.File {
		content, err := fs.ReadFile(reader, entry.Name)
		if err != nil {
			t.Fatalf("failed to read %s from zip: %v", entry.Name, err)
		}

		files[entry.Name] = string(content)
	}

	return files
}

func TestDownloadDocumentHandler(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)

	t.Run("downloads both files in a form Upload takes back", func(t *testing.T) {
		stored := map[string]string{
			"test.yaml": "title: Test\ndate: \"2026-01-01\"\ndraft: true\n",
			"test.md":   "# Test\n\nbody content",
		}

		s, dir := uploadStorage(t)
		writeNoteFiles(t, dir, stored)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/download?key=notes/test.yaml", nil)
		addAuthCookie(req)

		rec := httptest.NewRecorder()

		web.DownloadDocumentHandler(rec, req, *s, "notes/test.yaml", a)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
			t.Errorf("expected Content-Type application/zip, got %q", ct)
		}

		if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="test.zip"` {
			t.Errorf("unexpected Content-Disposition %q", cd)
		}

		downloaded := unzip(t, rec.Body.Bytes())
		if !maps.Equal(downloaded, stored) {
			t.Fatalf("downloaded files = %v, want %v", downloaded, stored)
		}

		upload := uploadRequest(t, "notes", map[string]string{
			"yaml-file": "test.yaml|" + downloaded["test.yaml"],
			"md-file":   "test.md|" + downloaded["test.md"],
		})
		addAuthCookie(upload)

		restored, restoredDir := uploadStorage(t)
		web.UploadDocumentHandler(httptest.NewRecorder(), upload, *restored, a)

		for name, want := range stored {
			got, err := os.ReadFile(filepath.Join(restoredDir, "notes", name))
			if err != nil || string(got) != want {
				t.Errorf("%s after uploading it again = %q, %v, want %q", name, got, err, want)
			}
		}
	})

	t.Run("returns 404 when one of the two files is missing", func(t *testing.T) {
		s, dir := uploadStorage(t)
		writeNoteFiles(t, dir, map[string]string{"test.yaml": "title: Test\n"})

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/download?key=notes/test.yaml", nil)
		addAuthCookie(req)

		rec := httptest.NewRecorder()

		web.DownloadDocumentHandler(rec, req, *s, "notes/test.yaml", a)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})

	t.Run("returns 400 for a key that isn't a document", func(t *testing.T) {
		s := *storagetest.New(t, t.TempDir())

		for _, key := range []string{"settings/sections.yaml", "notes/test.md", "notes/../settings/sections.yaml"} {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/download", nil)
			addAuthCookie(req)

			rec := httptest.NewRecorder()

			web.DownloadDocumentHandler(rec, req, s, key, a)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s: expected status 400, got %d", key, rec.Code)
			}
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
