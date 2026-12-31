package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	apperrors "timterests/internal/errors"
	"timterests/internal/model"
	"timterests/internal/service"
	"timterests/internal/storage"
)

// saveDocument writes the posted form to the document it names, or to a new one, and returns its key.
func saveDocument(r *http.Request, s storage.Storage) (string, *apperrors.AppError) {
	formData, err := extractFormData(r)
	if err != nil {
		return "", apperrors.ParseFormFailed(err)
	}

	docType, err := extractDocType(formData)
	if err != nil {
		return "", apperrors.BadRequest(err)
	}

	editing := formData["document-key"] != nil && formData["document-key"] != ""

	yamlKey, err := documentKey(formData, docType)
	if err != nil {
		return "", apperrors.BadRequest(err)
	}

	if editing {
		err = keepOtherFields(r.Context(), s, yamlKey, formData)
		if err != nil {
			return "", apperrors.StorageFailed(err)
		}
	} else {
		taken, err := documentExists(r.Context(), s, yamlKey)
		if err != nil {
			return "", apperrors.StorageFailed(err)
		}

		if taken {
			return "", apperrors.NameTaken(nil)
		}
	}

	meta, body, err := storage.RenderMarkdownDocument(formData)
	if err != nil {
		return "", apperrors.BadRequest(err)
	}

	err = s.WriteFile(r.Context(), strings.TrimSuffix(yamlKey, ".yaml")+".md", body)
	if err != nil {
		return "", apperrors.StorageFailed(err)
	}

	err = s.WriteFile(r.Context(), yamlKey, meta)
	if err != nil {
		return "", apperrors.StorageFailed(err)
	}

	return yamlKey, nil
}

// documentExists reports whether a document is already saved at key.
func documentExists(ctx context.Context, s storage.Storage, key string) (bool, error) {
	file, err := s.GetFile(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("failed to check for %s: %w", key, err)
	}

	storage.CloseLogged(file, key)

	return true, nil
}

// keepOtherFields copies the fields the form doesn't show from the saved document, so an edit never drops them.
func keepOtherFields(ctx context.Context, s storage.Storage, key string, formData map[string]any) error {
	saved := map[string]any{}

	err := s.GetPreparedFile(ctx, key, &saved)
	if err != nil {
		return fmt.Errorf("failed to read the saved document: %w", err)
	}

	for name, value := range saved {
		if _, shown := formData[name]; !shown {
			formData[name] = value
		}
	}

	return nil
}

func extractFormData(r *http.Request) (map[string]any, error) {
	err := r.ParseForm()
	if err != nil {
		return nil, fmt.Errorf("failed to parse form: %w", err)
	}

	formData := make(map[string]any)

	for key, values := range r.Form {
		switch key {
		case "tags":
			formData[key] = splitTags(values[0])
		case "draft":
			formData[key] = values[0] == "true"
		default:
			formData[key] = values[0]
		}
	}

	return formData, nil
}

// splitTags returns the tags in a comma-separated list, without blanks.
func splitTags(list string) []string {
	tags := []string{}

	for tag := range strings.SplitSeq(list, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tags = append(tags, tag)
		}
	}

	return tags
}

func extractDocType(formData map[string]any) (string, error) {
	docTypeAny, ok := formData["document-type"]
	if !ok {
		return "", errors.New("missing document type in form data")
	}

	docType, ok := docTypeAny.(string)
	if !ok || strings.TrimSpace(docType) == "" {
		return "", errors.New("invalid or missing document type in form data")
	}

	delete(formData, "document-type")

	return docType, nil
}

// documentKey returns the key of the document being edited, or a new one named from the form data.
func documentKey(formData map[string]any, docType string) (string, error) {
	key, _ := formData["document-key"].(string)
	delete(formData, "document-key")

	if key == "" {
		slug, err := generateSlug(formData, docType)
		if err != nil {
			return "", err
		}

		key = path.Clean(docType + "/" + slug + ".yaml")
	}

	if !validDocumentKey(key) || path.Dir(key) != docType {
		return "", errInvalidDocumentKey
	}

	return key, nil
}

func generateSlug(formData map[string]any, docType string) (string, error) {
	title, ok := formData["title"].(string)
	if !ok || strings.TrimSpace(title) == "" {
		return "", errors.New("invalid or missing title in form data")
	}

	sanitizedTitle := storage.SanitizeFilename(title)

	if docType == "notes" {
		noteDate, ok := formData["date"].(string)
		if !ok {
			return "", errors.New("invalid date in form data")
		}

		noteDate = service.FormatNoteDateForFilename(noteDate)

		return fmt.Sprintf("%s-%s", sanitizedTitle, noteDate), nil
	}

	err := model.ValidateSlug(sanitizedTitle)
	if err != nil {
		return "", fmt.Errorf("slug: %w", err)
	}

	return sanitizedTitle, nil
}
