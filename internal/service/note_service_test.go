package service_test

import (
	"context"
	"slices"
	"testing"
	"timterests/internal/service"
)

func TestListNotes(t *testing.T) {
	ctx := context.Background()
	s := testSetup(t, ctx)

	t.Run("returns all notes when tag is empty", func(t *testing.T) {
		notes, err := service.ListNotes(ctx, *s, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(notes) < 1 {
			t.Errorf("expected at least one note, got %d", len(notes))
		}
	})

	t.Run("returns all notes when tag is 'all'", func(t *testing.T) {
		notes, err := service.ListNotes(ctx, *s, "all")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(notes) < 1 {
			t.Errorf("expected at least one note with tag 'all', got %d", len(notes))
		}
	})

	t.Run("filters notes by tag", func(t *testing.T) {
		notes, err := service.ListNotes(ctx, *s, "tag1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(notes) < 1 {
			t.Errorf("expected at least one note with tag 'tag1', got %d", len(notes))
		}

		for _, note := range notes {
			if !slices.Contains(note.Tags, "tag1") {
				t.Errorf("note %q does not have tag 'tag1'", note.Title)
			}
		}
	})

	t.Run("returns empty slice for non-existent tag", func(t *testing.T) {
		notes, err := service.ListNotes(ctx, *s, "does-not-exist")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(notes) != 0 {
			t.Errorf("expected zero notes for non-existent tag, got %d", len(notes))
		}
	})

	t.Run("notes are sorted by date descending", func(t *testing.T) {
		notes, err := service.ListNotes(ctx, *s, "all")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		for i := 1; i < len(notes); i++ {
			if notes[i-1].Date < notes[i].Date {
				t.Errorf("notes not sorted by date desc: %q comes before %q", notes[i-1].Date, notes[i].Date)
			}
		}
	})
}

func TestGetNote(t *testing.T) {
	ctx := context.Background()
	s := testSetup(t, ctx)

	t.Run("retrieves note by key and id", func(t *testing.T) {
		note, err := service.GetNote(ctx, *s, "notes/test-note.yaml", 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if note.ID != "1" {
			t.Errorf("expected ID '1', got %q", note.ID)
		}

		if note.Title != "Test Note" {
			t.Errorf("expected title 'Test Note', got %q", note.Title)
		}

		if note.Date == "" {
			t.Error("expected date to be populated, got empty string")
		}
	})

	t.Run("returns error for non-existent key", func(t *testing.T) {
		_, err := service.GetNote(ctx, *s, "notes/does-not-exist.yaml", 0)
		if err == nil {
			t.Error("expected error for non-existent file, got nil")
		}
	})
}

func TestGetLatestNote(t *testing.T) {
	ctx := context.Background()
	s := testSetup(t, ctx)

	t.Run("returns the most recent note", func(t *testing.T) {
		note, err := service.GetLatestNote(ctx, *s)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if note.Title == "" {
			t.Error("expected latest note title to be populated, got empty string")
		}

		if note.Date == "" {
			t.Error("expected latest note date to be populated, got empty string")
		}
	})
}

func TestFormatNoteDateForFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"2026-01-15", "01-15-2026"},
		{"2024-12-31", "12-31-2024"},
		{"invalid", "invalid"}, // fallback: return as-is
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := service.FormatNoteDateForFilename(tc.input)
			if got != tc.expected {
				t.Errorf("FormatNoteDateForFilename(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}
}
