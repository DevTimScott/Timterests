package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"timterests/cmd/web"
	"timterests/internal/model"
	"timterests/internal/service"
	"timterests/internal/storage/storagetest"

	"github.com/PuerkitoBio/goquery"
)

func TestNoteListRendering(t *testing.T) {
	s := testSetup(t, context.Background())

	t.Run("render note list page", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
		rec := httptest.NewRecorder()

		web.NotesPageHandler(rec, req, *s, "")

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}
		// Expect the title of the webpage to be present.
		if doc.Find("title").Length() == 0 {
			t.Error("expected title element to be rendered, but it wasn't")
		}
		// Expect the page name to be set correctly.
		categoryTitle := "Notes"
		if actualPageName := doc.Find("h1.category-title").Text(); actualPageName != categoryTitle {
			t.Errorf("expected page name %q, got %q", categoryTitle, actualPageName)
		}
		// Expect the container element to be present.
		if doc.Find(`[id="notes-container"]`).Length() == 0 {
			t.Error("expected container element to be rendered, but it wasn't")
		}
	})
	t.Run("render notes with a selected tag", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
		rec := httptest.NewRecorder()

		tag := "tag1"
		web.NotesPageHandler(rec, req, *s, tag)

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}
		// Expect at least one note to be rendered.
		if doc.Find(`a.card-container`).Length() == 0 {
			t.Error("expected at least one note to be rendered, but none were")
		}
		// Expect every tag to stay listed, with only the selected one marked.
		if got := doc.Find(`a.tag-link`).Length(); got != 2 {
			t.Errorf("expected 2 tag links, got %d", got)
		}

		if got := doc.Find(`a.tag-link[aria-current]`).Text(); got != tag {
			t.Errorf("expected selected tag %q, got %q", tag, got)
		}
	})

	t.Run("exclude notes that do not have the selected tag", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
		rec := httptest.NewRecorder()

		// Enter a non-existent tag to get zero results back (filter all notes).
		tag := "non-existent-tag"
		web.NotesPageHandler(rec, req, *s, tag)

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}
		// Expect no notes to be rendered.
		if doc.Find(`a.card-container`).Length() > 0 {
			t.Error("expected no notes to be rendered, but some were")
		}
	})
}

func TestNoteRendering(t *testing.T) {
	s := testSetup(t, context.Background())

	t.Run("render note page", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes/test-note", nil)
		rec := httptest.NewRecorder()

		web.GetNoteHandler(rec, req, *s, "test-note")

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}

		// Expect the title of the webpage to be present
		if doc.Find("title").Length() == 0 {
			t.Error("expected title element to be rendered, but it wasn't")
		}

		// Expect the note content to be present
		if doc.Find("#note-container").Length() == 0 {
			t.Error("expected note container to be rendered, but it wasn't")
		}

		// Expect headers to be present
		if doc.Find("h1").Length() == 0 {
			t.Error("expected h1 element to be rendered, but it wasn't")
		}

		if doc.Find("h2").Length() == 0 {
			t.Error("expected h2 element to be rendered, but it wasn't")
		}

		// Expect the created and last updated dates to be shown separately.
		facts := doc.Find("#note-container .detail-facts").Text()
		for _, want := range []string{"Created2026-01-01", "Last updated2026-01-15"} {
			if !strings.Contains(strings.Join(strings.Fields(facts), " "), want) {
				t.Errorf("expected note details to contain %q, got %q", want, facts)
			}
		}
	})
}

func TestNoteYearOfTheWork(t *testing.T) {
	for year, want := range map[string]bool{"": false, "2026": false, "2023": true} {
		var page strings.Builder

		note := model.Note{Date: "2026-01-01", Year: year}

		display := web.NoteDisplay(note, model.DisplayContent{}, model.Project{}, model.Note{}, model.Note{})

		err := display.Render(context.Background(), &page)
		if err != nil {
			t.Fatalf("failed to render note: %v", err)
		}

		if got := strings.Contains(page.String(), "<dt>From</dt>"); got != want {
			t.Errorf("year %q: From shown = %t, want %t", year, got, want)
		}
	}
}

func TestNotesGroupedByYear(t *testing.T) {
	s := storagetest.New(t, t.TempDir())

	for name, meta := range map[string]string{
		"old-work": "title: Old work\ndate: \"2026-06-01\"\nyear: 2023\n",
		"new-work": "title: New work\ndate: \"2027-01-01\"\n",
		"mid-work": "title: Mid work\ndate: \"2026-01-01\"\n",
	} {
		for ext, content := range map[string]string{".yaml": meta, ".md": "Body"} {
			err := s.WriteFile(context.Background(), "notes/"+name+ext, []byte(content))
			if err != nil {
				t.Fatalf("failed to write note: %v", err)
			}
		}
	}

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
	rec := httptest.NewRecorder()

	web.NotesPageHandler(rec, req, *s, "")

	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("failed to read template: %v", err)
	}

	if got := doc.Find(".notes-year > h2").Text(); got != "202720262023" {
		t.Errorf("year headings = %q, want 2027, 2026, 2023", got)
	}

	if got := doc.Find(".notes-year").Last().Text(); !strings.Contains(got, "Old work") {
		t.Errorf("expected Old work under 2023, got %q", got)
	}
}

func TestNoteLinksToNeighbours(t *testing.T) {
	s := storagetest.New(t, t.TempDir())

	for name, date := range map[string]string{"first": "2026-01-01", "second": "2026-02-01", "third": "2026-03-01"} {
		for ext, content := range map[string]string{".yaml": "title: " + name + "\ndate: \"" + date + "\"\n", ".md": "Body"} {
			err := s.WriteFile(context.Background(), "notes/"+name+ext, []byte(content))
			if err != nil {
				t.Fatalf("failed to write note: %v", err)
			}
		}
	}

	for slug, want := range map[string][2]string{
		"first": {"", "/notes/second"}, "second": {"/notes/first", "/notes/third"}, "third": {"/notes/second", ""},
	} {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes/"+slug, nil)
		rec := httptest.NewRecorder()

		web.GetNoteHandler(rec, req, *s, slug)

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}

		got := [2]string{doc.Find("a.note-older").AttrOr("href", ""), doc.Find("a.note-newer").AttrOr("href", "")}
		if got != want {
			t.Errorf("%s: older and newer = %v, want %v", slug, got, want)
		}
	}
}

func TestNoteLastUpdated(t *testing.T) {
	for updated, want := range map[string]bool{"": false, "2026-01-01": false, "2026-01-15": true} {
		var page strings.Builder

		note := model.Note{Date: "2026-01-01", Updated: updated}

		display := web.NoteDisplay(note, model.DisplayContent{}, model.Project{}, model.Note{}, model.Note{})

		err := display.Render(t.Context(), &page)
		if err != nil {
			t.Fatalf("failed to render note: %v", err)
		}

		if got := strings.Contains(page.String(), "Last updated"); got != want {
			t.Errorf("updated %q: last updated shown = %t, want %t", updated, got, want)
		}
	}
}

func TestGetNoteNotFound(t *testing.T) {
	s := testSetup(t, context.Background())
	t.Run("returns 404 for non-existent note ID", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/note?id=non-existent-id", nil)
		rec := httptest.NewRecorder()

		web.GetNoteHandler(rec, req, *s, "non-existent-id")

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})
}

func TestFormatDateForFilename(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"valid date", "2026-01-15", "01-15-2026"},
		{"invalid date returns original", "not-a-date", "not-a-date"},
		{"empty string", "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := web.FormatDateForFilename(tc.input)
			if got != tc.expected {
				t.Errorf("FormatDateForFilename(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}
}

func TestNoteCardConversion(t *testing.T) {
	ctx := context.Background()
	s := testSetup(t, ctx)

	t.Run("note to card conversion", func(t *testing.T) {
		testNotePath := "notes/test-note.yaml"

		note, err := service.GetNote(ctx, *s, testNotePath, 1)
		if err != nil {
			t.Fatalf("failed to get note: %v", err)
		}

		card := web.NoteCard(*note)

		if card.Title != note.Title {
			t.Errorf("expected card title %q, got %q", note.Title, card.Title)
		}

		if card.Subtitle != note.Subtitle {
			t.Errorf("expected card subtitle %q, got %q", note.Subtitle, card.Subtitle)
		}

		if card.Get != "/notes/test-note" {
			t.Errorf("expected card get URL '/notes/test-note', got %q", card.Get)
		}
	})
}
