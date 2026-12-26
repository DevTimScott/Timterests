package web

import (
	"context"
	"log"
	"net/http"
	"reflect"
	"slices"

	apperrors "timterests/internal/errors"

	"timterests/internal/model"
	"timterests/internal/sections"
	"timterests/internal/service"
	"timterests/internal/storage"
)

// NotesPageHandler renders the notes page with every tag, listing only notes with currentTag when it is set.
func NotesPageHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, currentTag string) {
	var tags []string

	notes, err := service.ListNotes(r.Context(), s, "all")
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "NotesPageHandler", "listNotes")

		return
	}

	for i := range notes {
		v := reflect.ValueOf(notes[i])
		tags = storage.GetTags(v, tags)
	}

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

			err = renderHTML(w, r, http.StatusOK, NotePage(note, dc, noteProject(r.Context(), s, note)))
			if err != nil {
				HandleError(w, r, apperrors.RenderFailed(err), "GetNoteHandler", "render")

				return
			}

			return
		}
	}

	HandleError(w, r, apperrors.NotFound(nil), "GetNoteHandler", "findNote")
}

// noteProject returns the project note came from, or an empty one when it has none or it isn't public.
func noteProject(ctx context.Context, s storage.Storage, note model.Note) model.Project {
	if note.Project == "" || !sections.FromContext(ctx).IsPublic("projects") {
		return model.Project{}
	}

	projects, err := service.ListProjects(ctx, s, "all")
	if err != nil {
		log.Printf("noteProject: failed to list projects: %v", err)
	}

	for _, project := range projects {
		if project.Slug() == note.Project {
			return project
		}
	}

	return model.Project{}
}

func FormatDateForFilename(dateStr string) string {
	return service.FormatNoteDateForFilename(dateStr)
}
