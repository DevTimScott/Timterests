package web_test

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"timterests/cmd/web"
	"timterests/internal/auth"
	"timterests/internal/storage"
	"timterests/internal/storage/storagetest"

	"github.com/PuerkitoBio/goquery"
)

// editableDocuments names one fixture of each document type.
func editableDocuments() []string {
	return []string{
		"notes/test-note.yaml", "projects/test-project.yaml",
		"reading-list/test-book.yaml", "letters/test-letter.yaml",
	}
}

// editableStorage returns storage over a copy of the fixtures, so a test can save to it.
func editableStorage(t *testing.T) *storage.Storage {
	t.Helper()

	dir := t.TempDir()

	err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "storage", "testdata")))
	if err != nil {
		t.Fatalf("failed to copy fixtures: %v", err)
	}

	return storagetest.New(t, dir)
}

// parsePage parses a successful response.
func parsePage(t *testing.T, rec *httptest.ResponseRecorder) *goquery.Document {
	t.Helper()

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	return doc
}

// openEditor returns the editor for key and the values it would post.
func openEditor(t *testing.T, s *storage.Storage, key string) (*goquery.Document, url.Values) {
	t.Helper()

	a, addAuthCookie := testAuthentication(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents/edit", nil)
	rec := httptest.NewRecorder()

	addAuthCookie(req)
	web.EditDocumentHandler(rec, req, *s, key, a)

	doc := parsePage(t, rec)
	form := url.Values{}

	doc.Find(".edit-form input").Each(func(_ int, field *goquery.Selection) {
		form.Set(field.AttrOr("name", ""), field.AttrOr("value", ""))
	})
	doc.Find(".edit-form textarea").Each(func(_ int, field *goquery.Selection) {
		form.Set(field.AttrOr("name", ""), field.Text())
	})
	doc.Find(".edit-form select").Each(func(_ int, field *goquery.Selection) {
		form.Set(field.AttrOr("name", ""), field.Find("option[selected]").AttrOr("value", ""))
	})

	return doc, form
}

// saveEdit posts the editor's form.
func saveEdit(t *testing.T, s *storage.Storage, form url.Values) *httptest.ResponseRecorder {
	t.Helper()

	a, addAuthCookie := testAuthentication(t)
	req := httptest.NewRequestWithContext(
		t.Context(), http.MethodPost, "/admin/documents/edit", strings.NewReader(form.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()

	addAuthCookie(req)
	web.SaveEditHandler(rec, req, *s, a)

	return rec
}

// savedFields returns the YAML fields of the document at key.
func savedFields(t *testing.T, s *storage.Storage, key string) map[string]any {
	t.Helper()

	fields := map[string]any{}

	err := s.GetPreparedFile(t.Context(), key, &fields)
	if err != nil {
		t.Fatalf("failed to read %s: %v", key, err)
	}

	return fields
}

func TestEditHandlersNeedSignIn(t *testing.T) {
	s := testSetup(t, t.Context())
	a := auth.NewAuth("test-session", "test-signing-key-at-least-32-chars!!")
	key := "notes/test-note.yaml"

	for name, handler := range map[string]func(http.ResponseWriter, *http.Request){
		"edit": func(w http.ResponseWriter, r *http.Request) { web.EditDocumentHandler(w, r, *s, key, a) },
		"save": func(w http.ResponseWriter, r *http.Request) { web.SaveEditHandler(w, r, *s, a) },
		"view": func(w http.ResponseWriter, r *http.Request) { web.ViewDocumentHandler(w, r, *s, key, a) },
	} {
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Errorf("%s: got %d to %q, want a redirect to /login", name, rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestEditButtonStartsHiddenOnEveryType(t *testing.T) {
	s := testSetup(t, t.Context())
	a, addAuthCookie := testAuthentication(t)

	for _, key := range editableDocuments() {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents/view", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.ViewDocumentHandler(rec, req, *s, key, a)

		button := parsePage(t, rec).Find(".edit-button")
		if button.Length() != 1 {
			t.Fatalf("%s: found %d edit buttons, want 1", key, button.Length())
		}

		if _, hidden := button.Attr("hidden"); !hidden {
			t.Errorf("%s: the edit button must start hidden", key)
		}

		if got, want := button.AttrOr("hx-get", ""), "/admin/documents/edit?key="+url.QueryEscape(key); got != want {
			t.Errorf("%s: edit button opens %q, want %q", key, got, want)
		}
	}
}

func TestSavingWithoutChangesKeepsEveryField(t *testing.T) {
	s := editableStorage(t)

	for _, key := range editableDocuments() {
		before := savedFields(t, s, key)
		_, form := openEditor(t, s, key)

		page := parsePage(t, saveEdit(t, s, form))
		if page.Find("#main-content .edit-button").Length() != 1 {
			t.Errorf("%s: saving should reply with the document's page", key)
		}

		after := savedFields(t, s, key)

		if path.Dir(key) == "notes" {
			delete(before, "updated")
			delete(after, "updated")
		}

		maps.DeleteFunc(after, func(name string, value any) bool { return before[name] == nil && value == "" })

		if !reflect.DeepEqual(before, after) {
			t.Errorf("%s: fields after saving = %v, want %v", key, after, before)
		}
	}
}

func TestSavedTextComesBackAsTyped(t *testing.T) {
	s := editableStorage(t)
	typed := "Tim's \"quotes\" & more\n\n```go\nif a < b && c {\n```"

	for _, key := range editableDocuments() {
		_, form := openEditor(t, s, key)
		form.Set("title", "Tim's new title")
		form.Set("body", typed)

		page := parsePage(t, saveEdit(t, s, form))
		if got := page.Find("#main-content h1").First().Text(); got != "Tim's new title" {
			t.Errorf("%s: page title after saving = %q", key, got)
		}

		_, form = openEditor(t, s, key)
		if form.Get("body") != typed || form.Get("title") != "Tim's new title" {
			t.Errorf("%s: editor shows %q and %q after saving", key, form.Get("title"), form.Get("body"))
		}
	}
}

func TestEditingKeepsTheSameFile(t *testing.T) {
	for _, key := range editableDocuments() {
		s := editableStorage(t)

		before, err := web.ListAllDocuments(t.Context(), *s)
		if err != nil {
			t.Fatalf("failed to list documents: %v", err)
		}

		_, form := openEditor(t, s, key)
		form.Set("title", "New title")
		form.Set("date", "2023-05-01")
		saveEdit(t, s, form)

		after, err := web.ListAllDocuments(t.Context(), *s)
		if err != nil {
			t.Fatalf("failed to list documents: %v", err)
		}

		if len(after) != len(before) {
			t.Errorf("%s: %d files after a new title and date, want %d", key, len(after), len(before))
		}

		if fields := savedFields(t, s, key); fields["title"] != "New title" || fields["document-key"] != nil {
			t.Errorf("%s: unexpected saved fields: %v", key, fields)
		}
	}
}

func TestEditingKeepsFieldsTheFormDoesNotShow(t *testing.T) {
	s := editableStorage(t)
	key := "notes/test-note.yaml"

	err := s.WriteFile(t.Context(), key, []byte("title: First name\ndate: \"2026-01-01\"\nsource: Not in the form\n"))
	if err != nil {
		t.Fatalf("failed to write %s: %v", key, err)
	}

	_, form := openEditor(t, s, key)
	saveEdit(t, s, form)

	if got := savedFields(t, s, key)["source"]; got != "Not in the form" {
		t.Errorf("source after saving = %v, want it kept", got)
	}
}

func TestLastUpdatedIsTodayOnlyWhenEditing(t *testing.T) {
	s := testSetup(t, t.Context())

	_, form := openEditor(t, s, "notes/test-note.yaml")
	if got, want := form.Get("updated"), time.Now().Format(time.DateOnly); got != want {
		t.Errorf("last updated when editing = %q, want %q", got, want)
	}

	if got := openNew(t, s, "notes").Find("#updated").AttrOr("value", "missing"); got != "" {
		t.Errorf("last updated on a new note = %q, want it blank", got)
	}
}

func TestCreatedDateIsTodayOnlyWhenNew(t *testing.T) {
	s := editableStorage(t)
	today := time.Now().Format(time.DateOnly)

	for docType, key := range map[string]string{"notes": "notes/test-note.yaml", "letters": "letters/test-letter.yaml"} {
		if got := openNew(t, s, docType).Find("#date").AttrOr("value", "missing"); got != today {
			t.Errorf("%s: date on a new document = %q, want %q", docType, got, today)
		}

		_, form := openEditor(t, s, key)
		if got, want := form.Get("date"), savedFields(t, s, key)["date"]; got != want {
			t.Errorf("%s: date when editing = %q, want the saved %q", docType, got, want)
		}
	}
}

func TestNewDocumentShowsItsTypesFields(t *testing.T) {
	s := testSetup(t, t.Context())

	for docType, field := range map[string]string{
		"notes": "#project", "projects": "#repository", "reading-list": "#author", "letters": "#occasion",
	} {
		if openNew(t, s, docType).Find(field).Length() != 1 {
			t.Errorf("%s: expected the editor to show %s", docType, field)
		}
	}
}

func TestSaveRejectsOtherDocumentTypes(t *testing.T) {
	s := editableStorage(t)

	for _, form := range []url.Values{
		{"document-type": {"images"}}, {"document-type": {"prompts"}}, {"document-type": {"notes/.."}},
		{"document-type": {"notes"}, "document-key": {"letters/test-letter.yaml"}},
	} {
		form.Set("title", "Sneaky")
		form.Set("date", "2026-01-01")

		if rec := saveEdit(t, s, form); rec.Code != http.StatusBadRequest {
			t.Errorf("saving %v: got %d, want 400", form, rec.Code)
		}
	}
}

func TestEditorRejectsOtherKeys(t *testing.T) {
	s := editableStorage(t)
	a, addAuthCookie := testAuthentication(t)

	for _, key := range []string{"", "settings/sections.yaml", "notes/../settings/sections.yaml", "notes/test-note.md"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents/edit", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.EditDocumentHandler(rec, req, *s, key, a)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("opening %q: got %d, want 400", key, rec.Code)
		}

		if key == "" {
			continue
		}

		form := url.Values{"document-type": {"notes"}, "document-key": {key}, "title": {"T"}, "date": {"2026-01-01"}}
		if rec := saveEdit(t, s, form); rec.Code != http.StatusBadRequest {
			t.Errorf("saving %q: got %d, want 400", key, rec.Code)
		}
	}
}

func TestNoteEditorOffersEveryProject(t *testing.T) {
	doc, form := openEditor(t, testSetup(t, t.Context()), "notes/test-note.yaml")

	if form.Get("project") != "timterests" {
		t.Errorf("selected project = %q, want timterests", form.Get("project"))
	}

	if doc.Find(`#project option[value="test-project"]`).Length() != 1 {
		t.Error("expected a project no note uses yet to be offered")
	}
}

// openNew returns the editor for a new document.
func openNew(t *testing.T, s *storage.Storage, docType string) *goquery.Document {
	t.Helper()

	a, addAuthCookie := testAuthentication(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents/new", nil)
	rec := httptest.NewRecorder()

	addAuthCookie(req)
	web.NewDocumentHandler(rec, req, *s, docType, a)

	return parsePage(t, rec)
}

// newDocument returns the values the editor of a new document would post.
func newDocument(t *testing.T, s *storage.Storage, docType string) url.Values {
	t.Helper()

	doc := openNew(t, s, docType)
	if value := doc.Find(".edit-form button[type=submit]").First().AttrOr("value", ""); value != "true" {
		t.Errorf("%s: pressing Enter should save a draft, but the first button sends draft=%q", docType, value)
	}

	return url.Values{
		"document-type": {doc.Find("input[name=document-type]").AttrOr("value", "")},
		"date":          {doc.Find("input[name=date]").AttrOr("value", "")},
		"title":         {"Half written"},
		"tags":          {""},
		"draft":         {"true"},
	}
}

func TestNewDraftThenPublish(t *testing.T) {
	for _, docType := range web.DocTypes() {
		s := editableStorage(t)

		rec := saveEdit(t, s, newDocument(t, s, docType))
		address := rec.Header().Get("Hx-Push-Url")

		if parsePage(t, rec).Find(".draft-label").Length() != 1 {
			t.Errorf("%s: a saved draft should be marked as one", docType)
		}

		if path.Dir(address) != "/"+docType {
			t.Fatalf("%s: new document's address = %q", docType, address)
		}

		key := strings.TrimPrefix(address, "/") + ".yaml"
		if savedFields(t, s, key)["draft"] != true {
			t.Errorf("%s: expected %s to be saved as a draft", docType, key)
		}

		_, form := openEditor(t, s, key)
		form.Set("title", "Finished")
		form.Set("draft", "false")

		rec = saveEdit(t, s, form)
		if parsePage(t, rec).Find(".draft-label").Length() != 0 || rec.Header().Get("Hx-Push-Url") != "" {
			t.Errorf("%s: publishing should drop the draft mark and keep the address", docType)
		}

		if fields := savedFields(t, s, key); fields["draft"] != false || fields["title"] != "Finished" {
			t.Errorf("%s: fields after publishing = %v", docType, fields)
		}
	}
}

func TestNewDocumentWithATakenNameIsRefused(t *testing.T) {
	s := editableStorage(t)
	saveEdit(t, s, newDocument(t, s, "projects"))

	before := savedFields(t, s, "projects/half-written.yaml")
	form := newDocument(t, s, "projects")
	form.Set("preview", "A different project with the same name")

	rec := saveEdit(t, s, form)
	if rec.Code != http.StatusConflict || rec.Header().Get("Hx-Push-Url") != "" {
		t.Errorf("saving a taken name: got %d, want 409 and no new address", rec.Code)
	}

	if after := savedFields(t, s, "projects/half-written.yaml"); !reflect.DeepEqual(after, before) {
		t.Errorf("the saved document changed from %v to %v", before, after)
	}
}

func TestHideThenPublishKeepsTheDocument(t *testing.T) {
	s := editableStorage(t)

	for _, key := range editableDocuments() {
		before := savedFields(t, s, key)
		doc, form := openEditor(t, s, key)

		if got := doc.Find(".edit-form button[type=submit]").Text(); got != "SaveHide" {
			t.Errorf("%s: submit buttons = %q, want Save then Hide", key, got)
		}

		form.Set("draft", "true")

		if parsePage(t, saveEdit(t, s, form)).Find(".draft-label").Length() != 1 {
			t.Errorf("%s: a hidden document should be marked as a draft", key)
		}

		if savedFields(t, s, key)["draft"] != true {
			t.Errorf("%s: expected it to be hidden", key)
		}

		_, form = openEditor(t, s, key)
		form.Set("draft", "false")
		saveEdit(t, s, form)

		after := savedFields(t, s, key)
		if after["draft"] != false || after["date"] != before["date"] || after["title"] != before["title"] {
			t.Errorf("%s: fields after publishing again = %v, want those of %v", key, after, before)
		}
	}
}
