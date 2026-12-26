package web

import (
	"cmp"
	"net/http"
	"slices"

	"timterests/cmd/web/components"
	apperrors "timterests/internal/errors"

	"timterests/internal/model"
	"timterests/internal/service"
	"timterests/internal/storage"
)

// tagOptions counts the notes under each tag, most used first, and always includes current.
func tagOptions(notes []model.Note, current string) []components.FilterOption {
	var options []components.FilterOption

	if current != "" {
		options = append(options, components.FilterOption{Value: current, Label: current})
	}

	for _, note := range notes {
		for _, tag := range note.Tags {
			options = countOption(options, tag, tag)
		}
	}

	return sortOptions(options)
}

// countOption adds one to the option for value, creating it when it isn't listed yet.
func countOption(options []components.FilterOption, value, label string) []components.FilterOption {
	i := slices.IndexFunc(options, func(option components.FilterOption) bool { return option.Value == value })
	if i < 0 {
		return append(options, components.FilterOption{Value: value, Label: label, Count: 1})
	}

	options[i].Count++

	return options
}

// sortOptions orders options by most used, then by name.
func sortOptions(options []components.FilterOption) []components.FilterOption {
	slices.SortFunc(options, func(a, b components.FilterOption) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Label, b.Label))
	})

	return options
}

// NotesPageHandler renders the notes page with every tag, listing only notes with currentTag when it is set.
func NotesPageHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, currentTag string) {
	notes, err := service.ListNotes(r.Context(), s, "all")
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "NotesPageHandler", "listNotes")

		return
	}

	tags := tagOptions(notes, currentTag)

	if currentTag != "" {
		notes = slices.DeleteFunc(notes, func(note model.Note) bool { return !slices.Contains(note.Tags, currentTag) })
	}

	err = renderHTML(w, r, http.StatusOK, NotesListPage(notes, tags, currentTag))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "NotesPageHandler", "render")
	}
}

func GetNoteHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, slug string) {
	notes, err := service.ListNotes(r.Context(), s, "all")
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "GetNoteHandler", "listNotes")

		return
	}

	for _, note := range notes {
		if note.Slug() == slug {
			body, err := s.GetDocumentBody(r.Context(), note.S3Key)
			if err != nil {
				HandleError(w, r, apperrors.NotFound(err), "GetNoteHandler", "getBody")

				return
			}

			dc := model.DisplayContent{
				ID:    note.ID,
				S3Key: note.S3Key,
				Body:  body,
			}

			err = renderHTML(w, r, http.StatusOK, NotePage(note, dc))
			if err != nil {
				HandleError(w, r, apperrors.RenderFailed(err), "GetNoteHandler", "render")

				return
			}

			return
		}
	}

	HandleError(w, r, apperrors.NotFound(nil), "GetNoteHandler", "findNote")
}

func FormatDateForFilename(dateStr string) string {
	return service.FormatNoteDateForFilename(dateStr)
}
