package web_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"timterests/cmd/web"
	"timterests/internal/model"
	"timterests/internal/sections"
	"timterests/internal/storage/storagetest"

	"github.com/PuerkitoBio/goquery"
)

func TestHomeHandler(t *testing.T) {
	s := testSetup(t, context.Background())

	t.Run("renders home page with latest note and featured project", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		web.HomeHandler(rec, req, *s)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if doc.Find("title").Length() == 0 {
			t.Error("expected title element to be rendered")
		}
	})
}

func TestIntroductionLinksPortfolio(t *testing.T) {
	t.Setenv("PORTFOLIO_URL", "https://portfolio.example")

	var buf bytes.Buffer

	err := web.Introduction().Render(context.Background(), &buf)
	if err != nil {
		t.Fatalf("failed to render introduction: %v", err)
	}

	doc, err := goquery.NewDocumentFromReader(&buf)
	if err != nil {
		t.Fatalf("failed to parse introduction: %v", err)
	}

	if got := doc.Find(`.home-lead a[href="https://portfolio.example"]`).Text(); got != "portfolio.example" {
		t.Errorf("expected the portfolio link to read portfolio.example, got %q", got)
	}
}

func TestHomeShowsLatestNotesAndTimterestsFirst(t *testing.T) {
	s := storagetest.New(t, t.TempDir())

	files := map[string]string{}
	for i := 1; i <= 6; i++ {
		files[fmt.Sprintf("notes/note-%d", i)] = fmt.Sprintf("title: Note %d\ndate: \"2026-0%d-01\"\n", i, i)
	}

	for _, title := range []string{"Alpha", "Beta", "Gamma", "Timterests"} {
		files["projects/"+strings.ToLower(title)] = "title: " + title + "\n"
	}

	for name, meta := range files {
		for ext, content := range map[string]string{".yaml": meta, ".md": "Body"} {
			err := s.WriteFile(t.Context(), name+ext, []byte(content))
			if err != nil {
				t.Fatalf("failed to write %s: %v", name, err)
			}
		}
	}

	ctx := sections.WithSettings(t.Context(), sections.Settings{"notes": sections.Public, "projects": sections.Public})
	rec := httptest.NewRecorder()

	web.HomeHandler(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil), *s)

	doc, err := goquery.NewDocumentFromReader(rec.Body)
	if err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	for list, want := range map[string][]string{
		".home-notes": {"Note 6", "Note 5", "Note 4", "Note 3", "Note 2"},
		".card-grid":  {"Timterests", "Alpha", "Beta"},
	} {
		got := doc.Find(list + " .card-container").Map(func(_ int, card *goquery.Selection) string {
			return card.AttrOr("aria-label", "")
		})
		if !slices.Equal(got, want) {
			t.Errorf("%s shows %v, want %v", list, got, want)
		}
	}
}

func TestRecentNotes(t *testing.T) {
	t.Parallel()

	for _, count := range []int{0, 1, 3} {
		t.Run(fmt.Sprintf("%d notes", count), func(t *testing.T) {
			t.Parallel()

			notes := make([]model.Note, count)
			for i := range notes {
				notes[i].Title = fmt.Sprintf("Note %d", i)
				notes[i].S3Key = fmt.Sprintf("notes/note-%d.yaml", i)
			}

			var buf bytes.Buffer

			err := web.RecentNotes(notes).Render(context.Background(), &buf)
			if err != nil {
				t.Fatalf("render failed: %v", err)
			}

			doc, err := goquery.NewDocumentFromReader(&buf)
			if err != nil {
				t.Fatalf("failed to parse response: %v", err)
			}

			if got := doc.Find(".home-notes .card-container").Length(); got != count {
				t.Errorf("expected %d notes, got %d", count, got)
			}

			if got := doc.Find(".home-row-text").Length() == 1; got != (count == 0) {
				t.Errorf("empty message shown = %v with %d notes", got, count)
			}
		})
	}
}
