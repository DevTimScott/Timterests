package server_test

import (
	"maps"
	"net/http"
	"os"
	"strings"
	"testing"

	"timterests/internal/sections"
	"timterests/internal/server"
	"timterests/internal/storage/storagetest"
)

// newServerWithDrafts serves the fixtures plus a draft of every type, with every section public. Extra
// files replace fixtures of the same name.
func newServerWithDrafts(t *testing.T, extra map[string]string) http.Handler {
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

	maps.Copy(files, extra)

	for key, content := range files {
		err = store.WriteFile(t.Context(), key, []byte(content))
		if err != nil {
			t.Fatalf("writing %s: %v", key, err)
		}
	}

	return server.NewServerWithStorage(store).Handler
}

func TestVisitorsNeverSeeDrafts(t *testing.T) {
	handler := newServerWithDrafts(t, nil)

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
	handler := newServerWithDrafts(t, nil)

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
	}
}

func TestAdminListsMixAndFilterDrafts(t *testing.T) {
	handler := newServerWithDrafts(t, nil)
	published := map[string]string{
		"/notes": "Test Note", "/projects": "Test Project", "/reading-list": "Test Book", "/letters": "Test Letter",
		"/projects/list": "Test Project", "/reading-list/list": "Test Book", "/letters/list": "Test Letter",
	}

	for path, title := range published {
		for show, want := range map[string][2]bool{
			"all": {true, true}, "published": {true, false}, "drafts": {false, true},
		} {
			rec := get(t, handler, path+"?show="+show, adminCookie(t))
			body := rec.Body.String()

			if got := [2]bool{strings.Contains(body, title), strings.Contains(body, "Secret plan")}; got != want {
				t.Errorf("%s showing %s: published and draft listed = %v, want %v", path, show, got, want)
			}

			if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
				t.Errorf("%s showing %s must not be cached, got %q", path, show, cc)
			}
		}
	}
}

func TestDraftsKeepTheirPlaceAndMark(t *testing.T) {
	body := get(t, newServerWithDrafts(t, nil), "/notes?show=all", adminCookie(t)).Body.String()

	if strings.Index(body, "Secret plan") > strings.Index(body, "Test Note") {
		t.Error("the newer draft should come before the older published note")
	}

	if strings.Count(body, `class="draft-badge"`) != 1 {
		t.Error("only the draft should be marked as one")
	}
}

func TestHiddenProjectLeavesItsNotes(t *testing.T) {
	link := `/projects/timterests"`
	filter := `value="timterests"`

	shown := newServerWithDrafts(t, nil)
	hidden := newServerWithDrafts(t, map[string]string{
		"projects/timterests.yaml": "title: Timterests\ndraft: true\n",
	})

	for path, mention := range map[string]string{
		"/": link, "/projects": link, "/notes/test-note": link, "/notes": filter, "/sitemap.xml": "/projects/timterests<",
	} {
		if !strings.Contains(get(t, shown, path, nil).Body.String(), mention) {
			t.Errorf("%s should mention the project while it is published", path)
		}

		rec := get(t, hidden, path, nil)
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), mention) {
			t.Errorf("%s: got %d, and it should not mention the hidden project", path, rec.Code)
		}
	}

	if rec := get(t, hidden, "/projects/timterests", nil); rec.Code != http.StatusNotFound {
		t.Errorf("hidden project as visitor: got %d, want 404", rec.Code)
	}
}
