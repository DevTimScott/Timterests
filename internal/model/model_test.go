package model_test

import (
	"testing"
	"timterests/internal/model"
)

func TestNoteValidate(t *testing.T) {
	t.Run("valid note passes validation", func(t *testing.T) {
		note := model.Note{
			Document: model.Document{Title: "My Note"},
			Date:     "2026-01-01",
		}

		err := note.Validate()
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("missing title fails validation", func(t *testing.T) {
		note := model.Note{Date: "2026-01-01"}

		err := note.Validate()
		if err == nil {
			t.Error("expected error for missing title, got nil")
		}
	})

	t.Run("missing date fails validation", func(t *testing.T) {
		note := model.Note{Document: model.Document{Title: "My Note"}}

		err := note.Validate()
		if err == nil {
			t.Error("expected error for missing date, got nil")
		}
	})
}

func TestProjectValidate(t *testing.T) {
	t.Run("valid project passes validation", func(t *testing.T) {
		p := model.Project{
			Document: model.Document{Title: "My Project"},
		}

		err := p.Validate()
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("missing title fails validation", func(t *testing.T) {
		p := model.Project{}

		err := p.Validate()
		if err == nil {
			t.Error("expected error for missing title, got nil")
		}
	})
}

func TestProjectTimespan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		start    string
		end      string
		expected string
	}{
		{"both dates", "2023-01", "2024-12", "Jan 2023 — Dec 2024"},
		{"one month", "2024-11", "2024-11", "Nov 2024"},
		{"ongoing project", "2024-03", "", "Mar 2024 — Present"},
		{"no dates", "", "", ""},
		{"no start ignores end", "", "2024-12", ""},
		{"other text stays as typed", "Early 2023", "", "Early 2023 — Present"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			p := model.Project{StartDate: tc.start, EndDate: tc.end}

			result := p.Timespan()
			if result != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, result)
			}
		})
	}
}

func TestLetterValidate(t *testing.T) {
	t.Run("valid letter passes validation", func(t *testing.T) {
		l := model.Letter{
			Document: model.Document{Title: "Dear Friend"},
			Date:     "2026-01-01",
		}

		err := l.Validate()
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("missing title fails validation", func(t *testing.T) {
		l := model.Letter{Date: "2026-01-01"}

		err := l.Validate()
		if err == nil {
			t.Error("expected error for missing title, got nil")
		}
	})

	t.Run("missing date fails validation", func(t *testing.T) {
		l := model.Letter{Document: model.Document{Title: "Dear Friend"}}

		err := l.Validate()
		if err == nil {
			t.Error("expected error for missing date, got nil")
		}
	})
}

func TestReadingListValidate(t *testing.T) {
	t.Run("valid book passes validation", func(t *testing.T) {
		r := model.ReadingList{
			Document: model.Document{Title: "Go Programming"},
			Author:   "Alan Donovan",
		}

		err := r.Validate()
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("missing title fails validation", func(t *testing.T) {
		r := model.ReadingList{Author: "Alan Donovan"}

		err := r.Validate()
		if err == nil {
			t.Error("expected error for missing title, got nil")
		}
	})

	t.Run("missing author fails validation", func(t *testing.T) {
		r := model.ReadingList{Document: model.Document{Title: "Go Programming"}}

		err := r.Validate()
		if err == nil {
			t.Error("expected error for missing author, got nil")
		}
	})
}

func TestDocumentSlug(t *testing.T) {
	for key, want := range map[string]string{
		"notes/building-timterests-2026-03-01.yaml": "building-timterests-2026-03-01",
		"reading-list/test-book.yaml":                  "test-book",
	} {
		d := model.Document{S3Key: key}
		if got := d.Slug(); got != want {
			t.Errorf("Slug(%q) = %q, want %q", key, got, want)
		}
	}
}
