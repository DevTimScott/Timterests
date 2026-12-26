package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"timterests/internal/auth"
	apperrors "timterests/internal/errors"
	"timterests/internal/model"
	"timterests/internal/service"
	"timterests/internal/storage"

	"github.com/a-h/templ"
)

type WriterFormData struct {
	Doc     model.Document
	Body    string
	DocType string
	Fields  templ.Component
}

func emptyFormData(ctx context.Context, s storage.Storage, docType string) WriterFormData {
	switch docType {
	case "projects":
		doc := model.Project{}

		return WriterFormData{Doc: doc.Document, DocType: "projects", Fields: ProjectFormContent(&doc)}
	case "reading-list":
		doc := model.ReadingList{}

		return WriterFormData{Doc: doc.Document, DocType: "reading-list", Fields: BookFormContent(&doc)}
	case "letters":
		doc := model.Letter{Date: time.Now().Format(time.DateOnly)}

		return WriterFormData{Doc: doc.Document, DocType: "letters", Fields: LetterFormContent(&doc)}
	default:
		doc := model.Note{Date: time.Now().Format(time.DateOnly)}

		return WriterFormData{Doc: doc.Document, DocType: "notes", Fields: NoteFormContent(&doc, allProjects(ctx, s))}
	}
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

func WriterPageHandler(
	w http.ResponseWriter,
	r *http.Request,
	s storage.Storage,
	docType, key string,
	typeID int,
	a *auth.Auth) {
	var (
		data WriterFormData
		err  error
	)

	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	if key != "" {
		data, err = getTypeContentRaw(r.Context(), docType, key, typeID, s)
		if err != nil {
			HandleError(w, r, apperrors.StorageFailed(err), "WriterPageHandler", "loadDocument")

			return
		}
	} else {
		data = emptyFormData(r.Context(), s, docType)
	}

	err = renderHTML(w, r, http.StatusOK, WriterPage(data))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "WriterPageHandler", "render")
	}
}

// WriterFormHandler renders an empty form for docType, for the writer's type picker.
func WriterFormHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, docType string, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	err := renderHTML(w, r, http.StatusOK, WriterFormContent(emptyFormData(r.Context(), s, docType)))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "WriterFormHandler", "render")
	}
}

func WriteDocumentHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, a *auth.Auth) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	_, err := saveDocument(r, s)
	if err != nil {
		HandleError(w, r, err, "WriteDocumentHandler", "saveDocument")

		return
	}

	RedirectPage(w, "/writer")
}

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
		yamlKey, err = unusedKey(r.Context(), s, yamlKey)
		if err != nil {
			return "", apperrors.StorageFailed(err)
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

// unusedKey returns key, or key with the first number that makes it free, so a new document never replaces another.
func unusedKey(ctx context.Context, s storage.Storage, key string) (string, error) {
	candidate := key

	for n := 2; ; n++ {
		file, err := s.GetFile(ctx, candidate)
		if errors.Is(err, storage.ErrNotFound) {
			return candidate, nil
		}

		if err != nil {
			return "", fmt.Errorf("failed to check for %s: %w", candidate, err)
		}

		storage.CloseLogged(file, candidate)

		candidate = fmt.Sprintf("%s-%d.yaml", strings.TrimSuffix(key, ".yaml"), n)
	}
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

func loadRawDoc[T any, PT interface {
	*T
	model.MetaSetter
}](ctx context.Context, key, idStr string, s storage.Storage) (model.Content[T], error) {
	var doc T
	PT(&doc).SetMeta(idStr, key)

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

// filledFormData returns the form for an existing document, with the title and subtitle taken off its Markdown.
func filledFormData(doc model.Document, raw, docType string, fields templ.Component) WriterFormData {
	subtitle, body := storage.SplitDocument(raw, doc.Subtitle)
	doc.Subtitle = subtitle

	return WriterFormData{Doc: doc, Body: body, DocType: docType, Fields: fields}
}

func getTypeContentRaw(ctx context.Context, docType, key string, id int, s storage.Storage) (WriterFormData, error) {
	idStr := strconv.Itoa(id)

	switch docType {
	case "notes":
		c, err := loadRawDoc[model.Note](ctx, key, idStr, s)
		if err != nil {
			return WriterFormData{}, err
		}

		return filledFormData(c.Doc.Document, c.Body, docType, NoteFormContent(&c.Doc, allProjects(ctx, s))), nil
	case "projects":
		c, err := loadRawDoc[model.Project](ctx, key, idStr, s)
		if err != nil {
			return WriterFormData{}, err
		}

		return filledFormData(c.Doc.Document, c.Body, docType, ProjectFormContent(&c.Doc)), nil
	case "reading-list":
		c, err := loadRawDoc[model.ReadingList](ctx, key, idStr, s)
		if err != nil {
			return WriterFormData{}, err
		}

		return filledFormData(c.Doc.Document, c.Body, docType, BookFormContent(&c.Doc)), nil
	case "letters":
		c, err := loadRawDoc[model.Letter](ctx, key, idStr, s)
		if err != nil {
			return WriterFormData{}, err
		}

		return filledFormData(c.Doc.Document, c.Body, docType, LetterFormContent(&c.Doc)), nil
	default:
		return WriterFormData{}, fmt.Errorf("unsupported document type: %s", docType)
	}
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
