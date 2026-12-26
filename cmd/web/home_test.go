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

	t.Run("renders home page with latest article and featured project", func(t *testing.T) {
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

func TestRecentArticles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		notes   int
		covers  int
		earlier int
	}{
		{"no notes", 0, 0, 0},
		{"one note", 1, 1, 0},
		{"covers only", 3, 3, 0},
		{"covers and earlier notes", 5, 3, 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			articles := make([]model.Article, tc.notes)
			for i := range articles {
				articles[i].Title = fmt.Sprintf("Note %d", i)
				articles[i].S3Key = fmt.Sprintf("articles/note-%d.yaml", i)
			}

			var buf bytes.Buffer

			err := web.RecentArticles(articles, tc.notes).Render(context.Background(), &buf)
			if err != nil {
				t.Fatalf("render failed: %v", err)
			}

			doc, err := goquery.NewDocumentFromReader(&buf)
			if err != nil {
				t.Fatalf("failed to parse response: %v", err)
			}

			if got := doc.Find(".note-cover").Length(); got != tc.covers {
				t.Errorf("expected %d covers, got %d", tc.covers, got)
			}

			if got := doc.Find(".note-cover-lead").Length(); got != min(tc.covers, 1) {
				t.Errorf("expected %d lead note, got %d", min(tc.covers, 1), got)
			}

			if got := doc.Find(".journal-item").Length(); got != tc.earlier {
				t.Errorf("expected %d earlier notes, got %d", tc.earlier, got)
			}
		})
	}
}
