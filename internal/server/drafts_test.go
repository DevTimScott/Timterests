package server_test

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"timterests/internal/sections"
	"timterests/internal/server"
	"timterests/internal/storage/storagetest"
)

// newServerWithDrafts serves the fixtures plus a draft of every type, with every section public.
func newServerWithDrafts(t *testing.T) http.Handler {
	t.Helper()

	t.Setenv("PORT", "18084")
	t.Setenv("SESSION_NAME", "test-session")
	t.Setenv("SESSION_KEY", "test-signing-key-at-least-32-chars!!")

	dir := t.TempDir()

	err := os.CopyFS(dir, os.DirFS("../../storage/testdata"))
	if err != nil {
		t.Fatalf("copying fixtures: %v", err)
	}

	store := storagetest.New(t, dir)
	files := map[string]string{sections.Key: ""}

	for _, name := range sections.Names() {
		files[sections.Key] += name + ": public\n"
		files[name+"/secret-plan.yaml"] = "title: Secret plan\ndraft: true\ndate: \"2099-01-01\"\n" +
			"startDate: \"2099-01\"\nproject: timterests\ntags: [secret-plan-tag]\n"
		files[name+"/secret-plan.md"] = "# Secret plan\n\nBody"
	}

	for key, content := range files {
		err = store.WriteFile(t.Context(), key, []byte(content))
		if err != nil {
			t.Fatalf("writing %s: %v", key, err)
		}
	}

	return server.NewServerWithStorage(store).Handler
}

func TestVisitorsNeverSeeDrafts(t *testing.T) {
	handler := newServerWithDrafts(t)

	for _, path := range []string{
		"/", "/notes", "/notes?project=timterests", "/notes/test-note", "/projects", "/projects/list",
		"/projects/timterests", "/reading-list", "/reading-list/list", "/letters", "/letters/list",
		"/rss.xml", "/sitemap.xml",
	} {
		for name, cookie := range map[string]*http.Cookie{"visitor": nil, "admin": adminCookie(t)} {
			rec := get(t, handler, path, cookie)
			if rec.Code != http.StatusOK {
				t.Errorf("%s as %s: got %d, want 200", path, name, rec.Code)
			}

			body := strings.ToLower(rec.Body.String())
			if strings.Contains(body, "secret plan") || strings.Contains(body, "secret-plan") {
				t.Errorf("%s as %s mentions a draft", path, name)
			}
		}
	}
}

func TestDraftPageOpensOnlyForAnAdmin(t *testing.T) {
	handler := newServerWithDrafts(t)

	for _, name := range sections.Names() {
		path := "/" + name + "/secret-plan"

		if rec := get(t, handler, path, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s as visitor: got %d, want 404", path, rec.Code)
		}

		rec := get(t, handler, path, adminCookie(t))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Draft, only you can see this") {
			t.Errorf("%s as admin: got %d, want the page marked as a draft", path, rec.Code)
		}

		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("%s as admin must not be cached, got %q", path, cc)
		}

		rec = get(t, handler, "/admin/documents/drafts?type="+name, adminCookie(t))
		if !strings.Contains(rec.Body.String(), path) {
			t.Errorf("%s drafts should link to %s", name, path)
		}
	}
}
