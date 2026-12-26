package server_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"timterests/internal/auth"
	"timterests/internal/sections"
	"timterests/internal/server"
	"timterests/internal/storage/storagetest"
)

// newServerWithSettings serves a copy of the fixtures with settings written to the sections key, or
// with no settings file when settings is empty.
func newServerWithSettings(t *testing.T, settings string) http.Handler {
	t.Helper()

	t.Setenv("PORT", "18083")
	t.Setenv("SESSION_NAME", "test-session")
	t.Setenv("SESSION_KEY", "test-signing-key-at-least-32-chars!!")

	dir := t.TempDir()

	err := os.CopyFS(dir, os.DirFS("../../storage/testdata"))
	if err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}

	store := storagetest.New(t, dir)

	if settings == "" {
		err = os.Remove(filepath.Join(dir, sections.Key))
	} else {
		err = store.WriteFile(t.Context(), sections.Key, []byte(settings))
	}

	if err != nil {
		t.Fatalf("setting up settings: %v", err)
	}

	return server.NewServerWithStorage(store).Handler
}

// adminCookie returns a session cookie for a signed-in admin.
func adminCookie(t *testing.T) *http.Cookie {
	t.Helper()

	a := auth.NewAuth("test-session", "test-signing-key-at-least-32-chars!!")
	rec := httptest.NewRecorder()

	err := a.SetSessionValue(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil),
		map[any]any{"email": "admin@example.com"})
	if err != nil {
		t.Fatalf("setting session: %v", err)
	}

	return rec.Result().Cookies()[0]
}

// get serves path, optionally as a signed-in admin.
func get(t *testing.T, handler http.Handler, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestHiddenSectionIs404AndNeverStored(t *testing.T) {
	handler := newServerWithSettings(t, "notes: admin\n")
	cookie := adminCookie(t)

	for _, path := range []string{"/notes", "/notes/test-note", "/rss.xml", "/letters"} {
		t.Run(path, func(t *testing.T) {
			rec := get(t, handler, path, nil)
			if rec.Code != http.StatusNotFound {
				t.Errorf("signed out: status = %d, want 404", rec.Code)
			}

			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("signed out: Cache-Control = %q, want no-store", cc)
			}

			rec = get(t, handler, path, cookie)
			if rec.Code != http.StatusOK {
				t.Errorf("admin: status = %d, want 200", rec.Code)
			}

			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("admin: Cache-Control = %q, want no-store", cc)
			}
		})
	}
}

func TestHiddenSectionLeavesPublicPages(t *testing.T) {
	handler := newServerWithSettings(t, "projects: public\n")

	home := get(t, handler, "/", nil).Body.String()
	if strings.Contains(home, `href="/notes"`) || strings.Contains(home, `href="/rss.xml"`) {
		t.Error("expected the home page and nav not to link a hidden section or its feed")
	}

	if !strings.Contains(home, `href="/projects"`) {
		t.Error("expected the home page to keep linking public sections")
	}

	sitemap := get(t, handler, "/sitemap.xml", nil).Body.String()
	if strings.Contains(sitemap, "/notes") {
		t.Error("expected the sitemap to leave out a hidden section")
	}
}

func TestSectionsAreHiddenUnlessSetPublic(t *testing.T) {
	handler := newServerWithSettings(t, "projects: public\n")

	for path, want := range map[string]int{
		"/":         http.StatusOK,
		"/projects": http.StatusOK,
		"/notes":    http.StatusNotFound,
		"/letters":  http.StatusNotFound,
	} {
		if rec := get(t, handler, path, nil); rec.Code != want {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, want)
		}
	}
}

func TestMissingSettingsLeaveOnlyHome(t *testing.T) {
	handler := newServerWithSettings(t, "")

	rec := get(t, handler, "/", nil)
	if rec.Code != http.StatusOK {
		t.Errorf("/: status = %d, want 200 with no settings file", rec.Code)
	}

	if strings.Contains(rec.Body.String(), "<nav") {
		t.Error("expected no nav bars when no section is public")
	}

	for _, path := range []string{
		"/notes", "/projects", "/reading-list", "/letters", "/letters/list", "/letters/test-letter",
	} {
		if rec := get(t, handler, path, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404 with no settings file", path, rec.Code)
		}
	}
}

func TestSettingsForARemovedSectionAreIgnored(t *testing.T) {
	handler := newServerWithSettings(t, "retired: public\nnotes: public\n")

	for path, want := range map[string]int{"/retired": http.StatusNotFound, "/notes": http.StatusOK} {
		if rec := get(t, handler, path, nil); rec.Code != want {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, want)
		}
	}
}

func TestFooterLinksRSSOnlyWithPublicNotes(t *testing.T) {
	for settings, want := range map[string]bool{"notes: public\n": true, "projects: public\n": false} {
		rec := get(t, newServerWithSettings(t, settings), "/", nil)

		if got := strings.Contains(rec.Body.String(), `<a href="/rss.xml"`); got != want {
			t.Errorf("settings %q: RSS link shown = %t, want %t", settings, got, want)
		}
	}
}

func TestNotesAndProjectsLinkOnlyWhenBothPublic(t *testing.T) {
	for settings, want := range map[string]bool{
		"notes: public\nprojects: public\n": true, "notes: public\n": false, "projects: public\n": false,
	} {
		handler := newServerWithSettings(t, settings)

		note := get(t, handler, "/notes/test-note", nil).Body.String()
		if got := strings.Contains(note, `<a href="/projects/timterests"`); got != want {
			t.Errorf("settings %q: note links its project = %t, want %t", settings, got, want)
		}

		project := get(t, handler, "/projects/timterests", nil).Body.String()
		if got := strings.Contains(project, `href="/notes/test-note"`); got != want {
			t.Errorf("settings %q: project links its note = %t, want %t", settings, got, want)
		}

		other := get(t, handler, "/projects/test-project", nil).Body.String()
		if strings.Contains(other, "Notes from this project") {
			t.Errorf("settings %q: project without notes shows a notes section", settings)
		}
	}
}

func TestNotesFilterByTagAndProject(t *testing.T) {
	handler := newServerWithSettings(t, "notes: public\nprojects: public\n")

	for query, want := range map[string]bool{
		"project=timterests": true, "tag=tag1&project=timterests": true, "tag=nope&project=timterests": false,
		"project=not-a-project": true,
	} {
		page := get(t, handler, "/notes?"+query, nil).Body.String()

		if got := strings.Contains(page, `href="/notes/test-note"`); got != want {
			t.Errorf("%s: note listed = %t, want %t", query, got, want)
		}

		if !strings.Contains(page, `name="project"`) {
			t.Errorf("%s: project dropdown missing", query)
		}
	}

	hidden := get(t, newServerWithSettings(t, "notes: public\n"), "/notes?project=timterests", nil).Body.String()
	if strings.Contains(hidden, `name="project"`) {
		t.Error("project dropdown shown while projects are hidden")
	}
}

func TestLettersCanBeMadePublic(t *testing.T) {
	handler := newServerWithSettings(t, "letters: public\n")

	rec := get(t, handler, "/letters", nil)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}

	if strings.Contains(rec.Body.String(), `hx-post="/logout"`) {
		t.Error("expected a public letters page to render without admin links")
	}
}

func TestAdminCanHideASection(t *testing.T) {
	handler := newServerWithSettings(t, "")

	form := url.Values{"notes": {"admin"}, "projects": {"public"}, "reading-list": {"public"},
		"letters": {"admin"}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/admin/sections",
		strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(adminCookie(t))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `id="sections-form"`) {
		t.Fatalf("save: status %d, want 200 with the form", rec.Code)
	}

	if rec := get(t, handler, "/notes", nil); rec.Code != http.StatusNotFound {
		t.Errorf("/notes after hiding: status = %d, want 404", rec.Code)
	}
}
