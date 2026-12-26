package web

import (
	"net/http"
	"reflect"

	apperrors "timterests/internal/errors"

	"timterests/internal/model"
	"timterests/internal/service"
	"timterests/internal/storage"
)

// NotesPageHandler renders the full notes page.
func NotesPageHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, currentTag, design string) {
	var tags []string

	notes, err := service.ListNotes(r.Context(), s, currentTag)
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "NotesPageHandler", "listNotes")

		return
	}

	for i := range notes {
		v := reflect.ValueOf(notes[i])
		tags = storage.GetTags(v, tags)
	}

	err = renderHTML(w, r, http.StatusOK, NotesListPage(notes, tags, design))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "NotesPageHandler", "render")
	}
}

// NotesListHandler renders just the note list, for the page's filter controls.
func NotesListHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, currentTag, design string) {
	notes, err := service.ListNotes(r.Context(), s, currentTag)
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "NotesListHandler", "listNotes")

		return
	}

	err = renderHTML(w, r, http.StatusOK, NotesList(notes, design))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "NotesListHandler", "render")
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
