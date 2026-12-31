package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"timterests/internal/auth"
	apperrors "timterests/internal/errors"
	"timterests/internal/model"
	"timterests/internal/service"
	"timterests/internal/storage"

	"github.com/a-h/templ"
)

// EditFormData is what the editor shows. Its document has no key when it is new.
type EditFormData struct {
	Doc     model.Document
	Body    string
	DocType string
	Fields  templ.Component
}

// EditDocumentHandler renders the editor for the document at key, to replace the document on its page.
func EditDocumentHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, key string, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	if !validDocumentKey(key) {
		HandleError(w, r, apperrors.BadRequest(errInvalidDocumentKey), "EditDocumentHandler", "validateKey")

		return
	}

	data, err := editFormData(r.Context(), s, path.Dir(key), key)
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "EditDocumentHandler", "loadDocument")

		return
	}

	err = renderHTML(w, r, http.StatusOK, EditForm(data))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "EditDocumentHandler", "render")
	}
}

// NewDocumentHandler renders the editor for a new document of docType, to replace its list.
func NewDocumentHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, docType string, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	if !slices.Contains(DocTypes(), docType) {
		HandleError(w, r, apperrors.BadRequest(errInvalidDocumentKey), "NewDocumentHandler", "validateType")

		return
	}

	data, err := editFormData(r.Context(), s, docType, "")
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "NewDocumentHandler", "loadForm")

		return
	}

	err = renderHTML(w, r, http.StatusOK, EditForm(data))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "NewDocumentHandler", "render")
	}
}

// SaveEditHandler saves an edited or new document and replies with its page, read back from storage.
func SaveEditHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	editedKey := r.FormValue("document-key")
	if editedKey != "" && !validDocumentKey(editedKey) {
		HandleError(w, r, apperrors.BadRequest(errInvalidDocumentKey), "SaveEditHandler", "validateKey")

		return
	}

	key, err := saveDocument(r, s)
	if err != nil {
		HandleError(w, r, err, "SaveEditHandler", "saveDocument")

		return
	}

	if editedKey == "" {
		w.Header().Set("Hx-Push-Url", documentPath(key))
	}

	ViewDocumentHandler(w, r, s, key, a)
}

// documentPath returns the address of the document at key.
func documentPath(key string) string {
	return "/" + strings.TrimSuffix(key, ".yaml")
}

// ViewDocumentHandler renders the page of the document at key from an address the edge never stores,
// so an admin sees a change at once while the public address may still hold the old copy.
func ViewDocumentHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, key string, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	if !validDocumentKey(key) {
		HandleError(w, r, apperrors.BadRequest(errInvalidDocumentKey), "ViewDocumentHandler", "validateKey")

		return
	}

	r = r.WithContext(service.WithDrafts(r.Context(), key))
	doc := model.Document{S3Key: key}

	switch path.Dir(key) {
	case "notes":
		GetNoteHandler(w, r, s, doc.Slug())
	case "projects":
		GetProjectHandler(w, r, s, doc.Slug())
	case "reading-list":
		GetReadingListBook(w, r, s, doc.Slug())
	case "letters":
		GetLetterHandler(w, r, s, doc.Slug())
	}
}

// editFormData returns the editor's contents for the document at key, or for a new docType when key is empty.
func editFormData(ctx context.Context, s storage.Storage, docType, key string) (EditFormData, error) {
	var (
		data EditFormData
		err  error
	)

	switch docType {
	case "notes":
		var c model.Content[model.Note]

		c, err = loadForEdit[model.Note](ctx, s, key)
		data = EditFormData{Doc: c.Doc.Document, Body: c.Body, Fields: NoteFormContent(&c.Doc, allProjects(ctx, s))}
	case "projects":
		var c model.Content[model.Project]

		c, err = loadForEdit[model.Project](ctx, s, key)
		data = EditFormData{Doc: c.Doc.Document, Body: c.Body, Fields: ProjectFormContent(&c.Doc)}
	case "reading-list":
		var c model.Content[model.ReadingList]

		c, err = loadForEdit[model.ReadingList](ctx, s, key)
		data = EditFormData{Doc: c.Doc.Document, Body: c.Body, Fields: BookFormContent(&c.Doc)}
	case "letters":
		var c model.Content[model.Letter]

		c, err = loadForEdit[model.Letter](ctx, s, key)
		data = EditFormData{Doc: c.Doc.Document, Body: c.Body, Fields: LetterFormContent(&c.Doc)}
	default:
		err = fmt.Errorf("unsupported document type: %s", docType)
	}

	if err != nil {
		return EditFormData{}, err
	}

	data.DocType = docType
	data.Doc.Subtitle, data.Body = storage.SplitDocument(data.Body, data.Doc.Subtitle)

	return data, nil
}

// loadForEdit returns the document at key with its Markdown as typed, or an empty one when key is empty.
func loadForEdit[T any, PT interface {
	*T
	model.MetaSetter
}](ctx context.Context, s storage.Storage, key string) (model.Content[T], error) {
	var doc T

	if key == "" {
		return model.Content[T]{}, nil
	}

	PT(&doc).SetMeta("0", key)

	err := s.GetPreparedFile(ctx, key, PT(&doc))
	if err != nil {
		return model.Content[T]{}, fmt.Errorf("failed to get raw file: %w", err)
	}

	body, err := s.GetDocumentBodyRaw(ctx, key)
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		return model.Content[T]{}, fmt.Errorf("failed to get raw body: %w", err)
	}

	return model.Content[T]{Doc: doc, Body: body}, nil
}

// allProjects returns every project a note can pick, or none if they can't be read.
func allProjects(ctx context.Context, s storage.Storage) []model.Project {
	projects, err := service.ListProjects(ctx, s, "all")
	if err != nil {
		log.Printf("allProjects: failed to list projects: %v", err)
	}

	return projects
}

// lastUpdated returns today's date for a note being edited, or nothing for a new one.
func lastUpdated(note *model.Note) string {
	if note.S3Key == "" {
		return ""
	}

	return time.Now().Format(time.DateOnly)
}

// createdDate returns the date saved with a document, or today's for a new one.
func createdDate(doc model.Document, date string) string {
	if doc.S3Key == "" {
		return time.Now().Format(time.DateOnly)
	}

	return date
}
