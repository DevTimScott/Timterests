package web

import (
	"net/http"
	"path"

	"timterests/internal/auth"
	apperrors "timterests/internal/errors"
	"timterests/internal/model"
	"timterests/internal/storage"
)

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

	data, err := getTypeContentRaw(r.Context(), path.Dir(key), key, 0, s)
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "EditDocumentHandler", "loadDocument")

		return
	}

	err = renderHTML(w, r, http.StatusOK, EditForm(data))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "EditDocumentHandler", "render")
	}
}

// SaveEditHandler saves an edited document and replies with its page, read back from storage.
func SaveEditHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	if !validDocumentKey(r.FormValue("document-key")) {
		HandleError(w, r, apperrors.BadRequest(errInvalidDocumentKey), "SaveEditHandler", "validateKey")

		return
	}

	key, err := saveDocument(r, s)
	if err != nil {
		HandleError(w, r, err, "SaveEditHandler", "saveDocument")

		return
	}

	ViewDocumentHandler(w, r, s, key, a)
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
