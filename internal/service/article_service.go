// Package service provides business logic for data retrieval and manipulation,
// decoupled from HTTP handlers.
package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"
	"time"
	"timterests/internal/model"
	"timterests/internal/storage"

	"github.com/aws/aws-sdk-go-v2/aws"
)

// ListNotes retrieves all notes from storage, optionally filtering by tag.
// Pass tag="" or tag="all" to retrieve all notes.
func ListNotes(ctx context.Context, s storage.Storage, tag string) ([]model.Note, error) {
	var notes []model.Note

	prefix := model.NotesFolder + "/"

	noteFiles, err := s.ListObjects(ctx, prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to list objects with prefix %q: %w", prefix, err)
	}

	mdKeys := make(map[string]bool, len(noteFiles))
	for _, obj := range noteFiles {
		key := aws.ToString(obj.Key)
		if strings.HasSuffix(key, ".md") {
			mdKeys[key] = true
		}
	}

	docIdx := 0

	for _, obj := range noteFiles {
		key := aws.ToString(obj.Key)

		if key == prefix || !strings.HasSuffix(key, ".yaml") {
			continue
		}

		if !mdKeys[strings.TrimSuffix(key, ".yaml")+".md"] {
			log.Printf("ListNotes: skipping %s — no paired .md body file", key)

			continue
		}

		note, err := GetNote(ctx, s, key, docIdx)
		if err != nil {
			return nil, err
		}

		docIdx++

		if tag == "all" || tag == "" || slices.Contains(note.Tags, tag) {
			notes = append(notes, *note)
		}
	}

	sort.Slice(notes, func(i, j int) bool {
		return notes[i].Date > notes[j].Date
	})

	return notes, nil
}

// GetNote retrieves a single note by its storage key and numeric ID.
func GetNote(ctx context.Context, s storage.Storage, key string, id int) (*model.Note, error) {
	return getDoc[model.Note](ctx, s, key, id)
}

// GetLatestNote retrieves the most recently dated note from storage.
// Notes are sorted by date descending; the first one is the latest.
func GetLatestNote(ctx context.Context, s storage.Storage) (*model.Note, error) {
	notes, err := ListNotes(ctx, s, "all")
	if err != nil {
		return nil, err
	}

	if len(notes) == 0 {
		return nil, errors.New("no notes found")
	}

	// Notes are sorted by date desc — first element is latest.
	latestNote := notes[0]

	return &latestNote, nil
}

// FormatNoteDateForFilename converts a date string (YYYY-MM-DD) to MM-DD-YYYY
// for use in filenames.
func FormatNoteDateForFilename(dateStr string) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}

	return t.Format("01-02-2006")
}
