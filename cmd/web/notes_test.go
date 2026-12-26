package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"timterests/cmd/web"
	"timterests/internal/service"

	"github.com/PuerkitoBio/goquery"
)

func TestNoteListRendering(t *testing.T) {
	s := testSetup(t, context.Background())

	t.Run("render note list page", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
		rec := httptest.NewRecorder()

		web.NotesPageHandler(rec, req, *s, "all", "list")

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
	t.Run("render note list only", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
		rec := httptest.NewRecorder()

		web.NotesListHandler(rec, req, *s, "all", "list")

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}
		// Expect the title of the webpage to not be rendered for the list.
		if doc.Find("title").Length() > 0 {
			t.Error("expected title element to not be rendered, but it was")
		}
		// Expect the page name element to not be rendered.
		if doc.Find("h1.category-title").Length() > 0 {
			t.Error("expected page name element to not be rendered, but it was")
		}
		// Expect the page-list to be rendered.
		if doc.Find(`ul#page-list`).Length() == 0 {
			t.Error("expected page-list element to be rendered, but it wasn't")
		}
	})
	t.Run("render notes with a selected tag", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
		rec := httptest.NewRecorder()

		tag := "tag1"
		web.NotesPageHandler(rec, req, *s, tag, "list")

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}
		// Expect the page-list to be rendered.
		if doc.Find(`ul#page-list`).Length() == 0 {
			t.Error("expected page-list element to be rendered, but it wasn't")
		}
		// Expect at least one note to be rendered.
		if doc.Find(`a.card-container`).Length() == 0 {
			t.Error("expected at least one note to be rendered, but none were")
		}
		// Expect the tag to contain the body of the tag filter.
		if actualTag := doc.Find(`li.card-tag`).First().Text(); actualTag != tag {
			t.Errorf("expected selected tag %q, got %q", tag, actualTag)
		}
	})

	t.Run("exclude notes that do not have the selected tag", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
		rec := httptest.NewRecorder()

		// Enter a non-existent tag to get zero results back (filter all notes).
		tag := "non-existent-tag"
		web.NotesPageHandler(rec, req, *s, tag, "list")

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to read template: %v", err)
		}
		// Expect the page-list to be rendered.
		if doc.Find(`ul#page-list`).Length() == 0 {
			t.Error("expected page-list element to be rendered, but it wasn't")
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

		// Expect the reading time estimate to be present and formatted correctly.
		readingTime := doc.Find("#note-container .reading-time").First().Text()
		if readingTime == "" {
			t.Error("expected reading time element to be rendered, but it wasn't")
		}

		if !strings.HasSuffix(readingTime, " min read") {
			t.Errorf("expected reading time to match \"X min read\", got %q", readingTime)
		}
	})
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

func TestNotesGridDesign(t *testing.T) {
	s := testSetup(t, context.Background())

	t.Run("render notes with grid design", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/notes?design=grid", nil,
		)
		rec := httptest.NewRecorder()

		web.NotesPageHandler(rec, req, *s, "all", "grid")

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if doc.Find("li.grid-list-element").Length() == 0 {
			t.Error("expected grid-list-element for grid design, but found none")
		}
	})

	t.Run("render notes with links design", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/notes?design=links", nil,
		)
		rec := httptest.NewRecorder()

		web.NotesPageHandler(rec, req, *s, "all", "links")

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if doc.Find("a.link-item").Length() == 0 {
			t.Error("expected link-item elements for links design, but found none")
		}
	})
}

func TestNoteCardConversion(t *testing.T) {
	ctx := context.Background()
	s := testSetup(t, ctx)

	t.Run("note to card conversion", func(t *testing.T) {
		testNotePath := "articles/test-note.yaml"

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
