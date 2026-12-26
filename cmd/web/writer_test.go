package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"testing"
	"time"
	"timterests/cmd/web"
	"timterests/internal/auth"
	"timterests/internal/storage/storagetest"

	"github.com/PuerkitoBio/goquery"
)

func TestWriterPageHandler(t *testing.T) {
	t.Run("redirects to login when unauthenticated", func(t *testing.T) {
		s := testSetup(t, context.Background())
		a := auth.NewAuth("test-session", "test-signing-key-at-least-32-chars!!")

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/writer", nil)
		rec := httptest.NewRecorder()

		web.WriterPageHandler(rec, req, *s, "notes", "", 0, a)

		if rec.Code != http.StatusSeeOther {
			t.Errorf("expected status %d, got %d", http.StatusSeeOther, rec.Code)
		}

		if loc := rec.Header().Get("Location"); loc != "/login" {
			t.Errorf("expected redirect to /login, got %q", loc)
		}
	})

	t.Run("renders full writer page when authenticated", func(t *testing.T) {
		s := testSetup(t, context.Background())
		a, addAuthCookie := testAuthentication(t)

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/writer", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)

		web.WriterPageHandler(rec, req, *s, "notes", "", 0, a)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if doc.Find("title").Length() == 0 {
			t.Error("expected title element")
		}

		if doc.Find("#writer-container").Length() == 0 {
			t.Error("expected writer-container element")
		}
	})

	t.Run("renders just the form from the form route", func(t *testing.T) {
		s := testSetup(t, t.Context())
		a, addAuthCookie := testAuthentication(t)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/writer/form?document-type=projects", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)

		web.WriterFormHandler(rec, req, *s, "projects", a)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if doc.Find("title").Length() > 0 {
			t.Error("expected no title element for partial render")
		}

		if doc.Find("#writer-form").Length() == 0 {
			t.Error("expected writer-form element in partial")
		}
	})

	t.Run("sets last updated to today only when editing", func(t *testing.T) {
		s := testSetup(t, context.Background())
		a, addAuthCookie := testAuthentication(t)

		for key, want := range map[string]string{"": "", "notes/test-note.yaml": time.Now().Format(time.DateOnly)} {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/writer", nil)
			rec := httptest.NewRecorder()

			addAuthCookie(req)

			web.WriterPageHandler(rec, req, *s, "notes", key, 1, a)

			doc, err := goquery.NewDocumentFromReader(rec.Body)
			if err != nil {
				t.Fatalf("failed to parse response: %v", err)
			}

			if got := doc.Find("#updated").AttrOr("value", "missing"); got != want {
				t.Errorf("key %q: last updated = %q, want %q", key, got, want)
			}
		}
	})

	t.Run("renders different doc type fields", func(t *testing.T) {
		s := testSetup(t, context.Background())
		a, addAuthCookie := testAuthentication(t)

		docTypes := []struct {
			name    string
			fieldID string
		}{
			{"notes", "date"},
			{"projects", "repository"},
			{"reading-list", "author"},
			{"letters", "occasion"},
		}

		for _, dt := range docTypes {
			t.Run(dt.name, func(t *testing.T) {
				req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/writer", nil)
				rec := httptest.NewRecorder()

				addAuthCookie(req)

				web.WriterPageHandler(rec, req, *s, dt.name, "", 0, a)

				doc, err := goquery.NewDocumentFromReader(rec.Body)
				if err != nil {
					t.Fatalf("failed to parse response: %v", err)
				}

				if doc.Find("#"+dt.fieldID).Length() == 0 {
					t.Errorf("expected #%s field for doc type %q", dt.fieldID, dt.name)
				}
			})
		}
	})
}

func TestWriteDocumentHandler(t *testing.T) {
	t.Run("redirects to login when unauthenticated", func(t *testing.T) {
		s := testSetup(t, context.Background())
		a := auth.NewAuth("test-session", "test-signing-key-at-least-32-chars!!")

		form := url.Values{}
		form.Set("document-type", "notes")
		form.Set("title", "Test")
		form.Set("subtitle", "Sub")
		form.Set("body", "Content")

		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodPost, "/write",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()

		web.WriteDocumentHandler(rec, req, *s, a)

		if rec.Code != http.StatusSeeOther {
			t.Errorf("expected status %d, got %d", http.StatusSeeOther, rec.Code)
		}
	})

	t.Run("writes document to storage", func(t *testing.T) {
		a, addAuthCookie := testAuthentication(t)

		s := storagetest.New(t, t.TempDir())

		form := url.Values{}
		form.Set("document-type", "projects")
		form.Set("title", "My Test Project")
		form.Set("subtitle", "A subtitle")
		form.Set("preview", "Preview text")
		form.Set("body", "Project body content")
		form.Set("tags", "go,testing")
		form.Set("imagePath", "")
		form.Set("repository", "https://github.com/test/repo")

		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodPost, "/write",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		addAuthCookie(req)

		rec := httptest.NewRecorder()

		web.WriteDocumentHandler(rec, req, *s, a)

		if rec.Code != http.StatusNoContent {
			t.Errorf("expected 204, got %d", rec.Code)
		}

		if loc := rec.Header().Get("Hx-Redirect"); loc != "/writer" {
			t.Errorf("expected HX-Redirect to /writer, got %q", loc)
		}
	})

	t.Run("rejects document types outside the content directories", func(t *testing.T) {
		a, addAuthCookie := testAuthentication(t)

		s := storagetest.New(t, t.TempDir())

		for _, docType := range []string{"images", "prompts", "notes/.."} {
			form := url.Values{}
			form.Set("document-type", docType)
			form.Set("title", "Sneaky")
			form.Set("body", "body")

			req := httptest.NewRequestWithContext(
				context.Background(), http.MethodPost, "/write",
				strings.NewReader(form.Encode()),
			)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			addAuthCookie(req)

			rec := httptest.NewRecorder()

			web.WriteDocumentHandler(rec, req, *s, a)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s: expected 400, got %d", docType, rec.Code)
			}
		}
	})
}

func TestEditingKeepsTheSameFile(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)

	for key, changes := range map[string]map[string]string{
		"notes/first-name-01-01-2026.yaml": {"title": "New title", "date": "2023-05-01"},
		"projects/first-name.yaml":         {"title": "New title"},
		"reading-list/first-name.yaml":     {"title": "New title"},
		"letters/first-name.yaml":          {"title": "New title", "date": "2023-05-01"},
	} {
		s := storagetest.New(t, t.TempDir())
		docType := path.Dir(key)

		for name, content := range map[string]string{
			key: "title: First name\ndate: \"2026-01-01\"\nsource: Not in the form\n",
			strings.TrimSuffix(key, ".yaml") + ".md": "# First name\n## Sub\n\nBody",
		} {
			err := s.WriteFile(t.Context(), name, []byte(content))
			if err != nil {
				t.Fatalf("failed to write %s: %v", name, err)
			}
		}

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/writer", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.WriterPageHandler(rec, req, *s, docType, key, 1, a)

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		form := url.Values{"subtitle": {"Sub"}, "body": {"Body"}}

		doc.Find(`#writer-form input[type="hidden"]`).Each(func(_ int, input *goquery.Selection) {
			form.Set(input.AttrOr("name", ""), input.AttrOr("value", ""))
		})

		for name, value := range changes {
			form.Set(name, value)
		}

		req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/write", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec = httptest.NewRecorder()

		addAuthCookie(req)
		web.WriteDocumentHandler(rec, req, *s, a)

		if rec.Code != http.StatusNoContent {
			t.Errorf("%s: expected 204, got %d", key, rec.Code)
		}

		docs, err := web.ListAllDocuments(t.Context(), *s)
		if err != nil {
			t.Fatalf("failed to list documents: %v", err)
		}

		if len(docs) != 2 {
			t.Errorf("%s: files after editing = %+v, want only the original .yaml and .md", key, docs)
		}

		saved := map[string]any{}

		err = s.GetPreparedFile(t.Context(), key, &saved)
		if err != nil {
			t.Fatalf("failed to read %s: %v", key, err)
		}

		if saved["title"] != "New title" || saved["document-key"] != nil || saved["source"] != "Not in the form" {
			t.Errorf("%s: unexpected saved fields: %v", key, saved)
		}
	}
}

func TestWriteRejectsKeysOutsideTheDocumentType(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := storagetest.New(t, t.TempDir())

	for _, key := range []string{
		"letters/other.yaml", "settings/sections.yaml", "notes/../settings/sections.yaml", "notes/a.md",
	} {
		form := url.Values{"document-type": {"notes"}, "document-key": {key}, "title": {"Sneaky"}, "date": {"2026-01-01"}}

		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/write", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.WriteDocumentHandler(rec, req, *s, a)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", key, rec.Code)
		}
	}
}
