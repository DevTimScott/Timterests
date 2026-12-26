package web_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"timterests/cmd/web"
	"timterests/internal/model"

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

func TestRecentNotes(t *testing.T) {
	t.Parallel()

	for _, count := range []int{0, 1, 3} {
		t.Run(fmt.Sprintf("%d notes", count), func(t *testing.T) {
			t.Parallel()

			notes := make([]model.Note, count)
			for i := range notes {
				notes[i].Title = fmt.Sprintf("Note %d", i)
				notes[i].S3Key = fmt.Sprintf("articles/note-%d.yaml", i)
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
