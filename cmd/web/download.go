package web

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path"
	"strings"

	"timterests/internal/auth"
	apperrors "timterests/internal/errors"
	"timterests/internal/storage"
)

// DownloadDocumentHandler sends the document at key as a zip of its two files, the pair Upload takes back.
func DownloadDocumentHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, key string, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		HandleError(w, r, apperrors.Unauthorized(nil), "DownloadDocumentHandler", "auth")

		return
	}

	if !validDocumentKey(key) {
		HandleError(w, r, apperrors.BadRequest(errInvalidDocumentKey), "DownloadDocumentHandler", "validateKey")

		return
	}

	archive, err := zipDocument(r.Context(), s, key)
	if errors.Is(err, storage.ErrNotFound) {
		HandleError(w, r, apperrors.NotFound(err), "DownloadDocumentHandler", "zipDocument")

		return
	}

	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "DownloadDocumentHandler", "zipDocument")

		return
	}

	fileName := strings.TrimSuffix(path.Base(key), ".yaml") + ".zip"

	w.Header().Set("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	w.Header().Set("Content-Type", "application/zip")

	_, err = w.Write(archive)
	if err != nil {
		log.Printf("DownloadDocumentHandler: failed to write response: %v", err)
	}
}

// zipDocument returns a zip of the .yaml file at key and the .md file beside it.
func zipDocument(ctx context.Context, s storage.Storage, key string) ([]byte, error) {
	var buf bytes.Buffer

	archive := zip.NewWriter(&buf)

	for _, name := range []string{key, strings.TrimSuffix(key, ".yaml") + ".md"} {
		err := addToZip(ctx, s, archive, name)
		if err != nil {
			return nil, err
		}
	}

	err := archive.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to finish zip of %s: %w", key, err)
	}

	return buf.Bytes(), nil
}

// addToZip copies the stored file at key into archive under its own file name.
func addToZip(ctx context.Context, s storage.Storage, archive *zip.Writer, key string) error {
	file, err := s.GetFile(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", key, err)
	}

	defer storage.CloseLogged(file, key)

	entry, err := archive.Create(path.Base(key))
	if err != nil {
		return fmt.Errorf("failed to add %s to zip: %w", key, err)
	}

	_, err = io.Copy(entry, file)
	if err != nil {
		return fmt.Errorf("failed to copy %s into zip: %w", key, err)
	}

	return nil
}
