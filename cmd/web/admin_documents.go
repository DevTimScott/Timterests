package web

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/aws/aws-sdk-go-v2/aws"

	"timterests/internal/auth"
	apperrors "timterests/internal/errors"
	"timterests/internal/model"
	"timterests/internal/service"
	"timterests/internal/storage"
)

const docsPerPage = 20

// DocumentInfo holds metadata about a stored document, which is a .yaml and a .md file of the same name.
type DocumentInfo struct {
	Filename     string // without its extension
	Key          string // the .yaml file's key
	DocType      string
	LastModified time.Time // of whichever file changed last
	Draft        bool
}

// DocTypes returns the content directories the admin dashboard lists. A function
// rather than a package variable so callers cannot mutate the shared slice.
func DocTypes() []string {
	return []string{"notes", "projects", "reading-list", "letters"}
}

// AdminDocumentsParams holds the data passed to the admin documents template.
type AdminDocumentsParams struct {
	Docs       []DocumentInfo
	Query      string
	DocType    string // empty means all types
	Show       string // all, published or drafts
	From       string // YYYY-MM-DD, inclusive
	To         string // YYYY-MM-DD, inclusive
	SortBy     string
	SortDir    string
	Page       int
	TotalPages int
	Total      int
	DocTypes   []string
}

// AdminDocumentsPageHandler handles the admin documents dashboard at /admin/documents.
func AdminDocumentsPageHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, a *auth.Auth) {
	renderAdminDocuments(w, r, s, a, AdminDocumentsPage)
}

// AdminDocumentsTableHandler renders just the documents table, for its search, sort and paging controls.
func AdminDocumentsTableHandler(w http.ResponseWriter, r *http.Request, s storage.Storage, a *auth.Auth) {
	renderAdminDocuments(w, r, s, a, AdminDocumentsTable)
}

// renderAdminDocuments filters, sorts and pages the documents from the query string, then renders them with view.
func renderAdminDocuments(
	w http.ResponseWriter,
	r *http.Request,
	s storage.Storage,
	a *auth.Auth,
	view func(AdminDocumentsParams) templ.Component) {
	if !a.IsAuthenticated(r) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)

		return
	}

	query := r.URL.Query().Get("q")
	docType := r.URL.Query().Get("type")
	show := r.URL.Query().Get("show")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	sortBy := r.URL.Query().Get("sort")
	sortDir := r.URL.Query().Get("dir")
	pageStr := r.URL.Query().Get("page")

	// An unrecognised type would otherwise filter everything away with no clue why.
	if docType != "" && !slices.Contains(DocTypes(), docType) {
		docType = ""
	}

	if show != service.DraftsOnly && show != service.PublishedOnly {
		show = service.AllDocuments
	}

	if sortBy == "" {
		sortBy = "filename"
	}

	if sortDir == "" {
		sortDir = "asc"
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	docs, err := ListAllDocuments(r.Context(), s)
	if err != nil {
		HandleError(w, r, apperrors.StorageFailed(err), "AdminDocumentsPageHandler", "listDocuments")

		return
	}

	docs = filterDocs(docs, query, docType, from, to)
	markDrafts(r.Context(), s, docs)
	docs = filterDrafts(docs, show)
	sortDocs(docs, sortBy, sortDir)

	// Paginate
	total := len(docs)
	totalPages := max((total+docsPerPage-1)/docsPerPage, 1)

	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * docsPerPage
	end := min(start+docsPerPage, total)

	params := AdminDocumentsParams{
		Docs:       docs[start:end],
		Query:      query,
		DocType:    docType,
		Show:       show,
		From:       from,
		To:         to,
		SortBy:     sortBy,
		SortDir:    sortDir,
		Page:       page,
		TotalPages: totalPages,
		Total:      total,
		DocTypes:   DocTypes(),
	}

	err = renderHTML(w, r, http.StatusOK, view(params))
	if err != nil {
		HandleError(w, r, apperrors.RenderFailed(err), "AdminDocumentsPageHandler", "render")
	}
}

// filterDocs narrows documents by filename search, document type, and modified
// date range. Empty values are ignored, so no filters returns everything.
func filterDocs(docs []DocumentInfo, query, docType, from, to string) []DocumentInfo {
	lower := strings.ToLower(query)
	// Dates that fail to parse are treated as absent rather than matching nothing.
	after, hasAfter := parseFilterDate(from)
	before, hasBefore := parseFilterDate(to)

	// "to" is inclusive, so compare against the end of that day.
	if hasBefore {
		before = before.AddDate(0, 0, 1)
	}

	filtered := docs[:0]

	for _, d := range docs {
		if lower != "" && !strings.Contains(strings.ToLower(d.Filename), lower) {
			continue
		}

		if docType != "" && d.DocType != docType {
			continue
		}

		if hasAfter && d.LastModified.Before(after) {
			continue
		}

		if hasBefore && !d.LastModified.Before(before) {
			continue
		}

		filtered = append(filtered, d)
	}

	return filtered
}

// markDrafts sets which documents are drafts. One that can't be read stays listed, so an admin can still fix it.
func markDrafts(ctx context.Context, s storage.Storage, docs []DocumentInfo) {
	for i := range docs {
		var doc model.Document

		err := s.GetPreparedFile(ctx, docs[i].Key, &doc)
		if err != nil {
			log.Printf("markDrafts: failed to read %s: %v", docs[i].Key, err)

			continue
		}

		docs[i].Draft = doc.Draft
	}
}

// filterDrafts returns the documents that show asks for: all of them, only drafts or only published ones.
func filterDrafts(docs []DocumentInfo, show string) []DocumentInfo {
	if show == service.AllDocuments {
		return docs
	}

	return slices.DeleteFunc(docs, func(d DocumentInfo) bool { return d.Draft != (show == service.DraftsOnly) })
}

func parseFilterDate(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}

	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, false
	}

	return parsed, true
}

// sortDocs sorts documents in-place by the given field and direction.
func sortDocs(docs []DocumentInfo, sortBy, sortDir string) {
	sort.Slice(docs, func(i, j int) bool {
		switch sortBy {
		case "modified":
			if sortDir == "desc" {
				return docs[i].LastModified.After(docs[j].LastModified)
			}

			return docs[i].LastModified.Before(docs[j].LastModified)
		default: // filename
			if sortDir == "desc" {
				return docs[i].Filename > docs[j].Filename
			}

			return docs[i].Filename < docs[j].Filename
		}
	})
}

// ListAllDocuments returns every document of every content type, one entry for each pair of files.
func ListAllDocuments(ctx context.Context, s storage.Storage) ([]DocumentInfo, error) {
	var docs []DocumentInfo

	listed := map[string]int{}

	for _, docType := range DocTypes() {
		objects, err := s.ListObjects(ctx, docType+"/")
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", docType, err)
		}

		for _, obj := range objects {
			file := aws.ToString(obj.Key)

			if file == "" || strings.HasSuffix(file, "/") {
				continue
			}

			key := strings.TrimSuffix(file, filepath.Ext(file)) + ".yaml"
			modified := aws.ToTime(obj.LastModified)

			if i, found := listed[key]; found {
				if modified.After(docs[i].LastModified) {
					docs[i].LastModified = modified
				}

				continue
			}

			listed[key] = len(docs)
			docs = append(docs, DocumentInfo{
				Filename:     strings.TrimSuffix(filepath.Base(key), ".yaml"),
				Key:          key,
				DocType:      docType,
				LastModified: modified,
			})
		}
	}

	return docs, nil
}

// buildDocumentsURL constructs a properly encoded URL for the admin documents
// page, carrying the active filters through sorting and pagination. It takes the
// params struct so adding a filter does not mean touching every call site.
func buildDocumentsURL(p AdminDocumentsParams, sortBy, sortDir string, page int) string {
	return "/admin/documents?" + documentsQuery(p, sortBy, sortDir, page)
}

// buildDocumentsTableURL is buildDocumentsURL for the table fragment route.
func buildDocumentsTableURL(p AdminDocumentsParams, sortBy, sortDir string, page int) string {
	return "/admin/documents/table?" + documentsQuery(p, sortBy, sortDir, page)
}

// documentsQuery encodes the active filters with the given sort and page.
func documentsQuery(p AdminDocumentsParams, sortBy, sortDir string, page int) string {
	v := url.Values{}

	for key, value := range map[string]string{
		"q":    p.Query,
		"type": p.DocType,
		"show": p.Show,
		"from": p.From,
		"to":   p.To,
	} {
		if value != "" {
			v.Set(key, value)
		}
	}

	v.Set("sort", sortBy)
	v.Set("dir", sortDir)
	v.Set("page", strconv.Itoa(page))

	return v.Encode()
}
