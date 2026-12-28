package web

import (
	"errors"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"timterests/internal/auth"
	apperrors "timterests/internal/errors"
	"timterests/internal/storage"
)

func DownloadDocumentHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, key string, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		HandleError(w, r, apperrors.Unauthorized(nil), "DownloadDocumentHandler", "auth")

		return
	}

	if key == "" {
		HandleError(w, r,
			apperrors.BadRequest(errors.New("missing document key")),
			"DownloadDocumentHandler", "validateKey")

		return
	}

	if base, ok := strings.CutSuffix(key, ".yaml"); ok {
		key = base + ".md"
	}

	if !filepath.IsLocal(key) {
		HandleError(w, r,
			apperrors.BadRequest(errors.New("invalid document key")),
			"DownloadDocumentHandler", "validateKey")

		return
	}

	file, err := s.GetFile(r.Context(), key)
	if errors.Is(err, storage.ErrNotFound) {
		HandleError(w, r, apperrors.NotFound(err), "DownloadDocumentHandler", "getFile")

		return
	}

	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "DownloadDocumentHandler", "getFile")

		return
	}

	defer storage.CloseLogged(file, key)

	fileName := filepath.Base(key)

	w.Header().Set("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	w.Header().Set("Content-Type", "text/markdown")

	_, err = io.Copy(w, file)
	if err != nil {
		log.Printf("DownloadDocumentHandler: failed to write response: %v", err)
	}
}
