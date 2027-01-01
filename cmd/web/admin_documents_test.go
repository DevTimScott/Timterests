package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"timterests/cmd/web"
	"timterests/internal/storage/storagetest"

	"github.com/PuerkitoBio/goquery"
)

func TestAdminDocumentsPageHandler(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := testSetup(t, context.Background())

	t.Run("redirects to login when unauthenticated", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/documents", nil)
		rec := httptest.NewRecorder()

		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusSeeOther {
			t.Errorf("expected status %d, got %d", http.StatusSeeOther, rec.Code)
		}

		if loc := rec.Header().Get("Location"); loc != "/login" {
			t.Errorf("expected redirect to /login, got %q", loc)
		}
	})

	t.Run("renders full page when authenticated", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/documents", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)

		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if doc.Find("title").Length() == 0 {
			t.Error("expected title element, but it wasn't found")
		}

		if doc.Find(`[id="admin-documents-container"]`).Length() == 0 {
			t.Error("expected admin-documents-container, but it wasn't found")
		}

		if doc.Find("h1.category-title").Text() != "Documents" {
			t.Errorf("expected page title 'Documents', got %q", doc.Find("h1.category-title").Text())
		}

		if doc.Find(`a[href="/admin/upload"]`).Length() != 1 {
			t.Error("expected the page to link the upload form")
		}

		if doc.Find("table.admin-table").Length() == 0 {
			t.Error("expected admin-table, but it wasn't found")
		}

		rows := doc.Find("table.admin-table tbody tr").Length()
		if got := doc.Find(`form[action="/download"] input[name="key"]`).Length(); got != rows {
			t.Errorf("expected a download action on each of %d rows, got %d", rows, got)
		}

		doc.Find("table.admin-table tbody tr").Each(func(_ int, row *goquery.Selection) {
			key := row.Find(`form[action="/download"] input[name="key"]`).AttrOr("value", "")
			want := "/admin/documents/edit?key=" + url.QueryEscape(key)

			if got := row.Find("button[hx-get]").AttrOr("hx-get", ""); got != want || !strings.HasSuffix(key, ".yaml") {
				t.Errorf("Edit opens %q, want %q", got, want)
			}
		})
	})

	t.Run("renders just the table from the table route", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/documents/table", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)

		web.AdminDocumentsTableHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if doc.Find("title").Length() > 0 {
			t.Error("expected no title element for partial render, but found one")
		}

		if doc.Find(`[id="documents-table-wrapper"]`).Length() == 0 {
			t.Error("expected documents-table-wrapper, but it wasn't found")
		}
	})

	t.Run("lists documents from all content types", func(t *testing.T) {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/documents", nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)

		web.AdminDocumentsPageHandler(rec, req, *s, a)

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		// Expect at least one row in the table body
		if doc.Find("table.admin-table tbody tr").Length() == 0 {
			t.Error("expected at least one document row, but found none")
		}
	})

	t.Run("search filters by filename", func(t *testing.T) {
		// Get unfiltered row count to compare against
		unfilteredReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/documents", nil)
		unfilteredRec := httptest.NewRecorder()

		addAuthCookie(unfilteredReq)
		web.AdminDocumentsPageHandler(unfilteredRec, unfilteredReq, *s, a)

		unfilteredDoc, err := goquery.NewDocumentFromReader(unfilteredRec.Body)
		if err != nil {
			t.Fatalf("failed to parse unfiltered response: %v", err)
		}

		totalRows := 0

		unfilteredDoc.Find("table.admin-table tbody tr").Each(func(_ int, row *goquery.Selection) {
			if row.Find("td").Length() > 1 {
				totalRows++
			}
		})

		// Search for a query that matches a subset of documents
		const query = "test-note"

		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/admin/documents?q="+query, nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		matchingRows := 0

		doc.Find("table.admin-table tbody tr").Each(func(_ int, row *goquery.Selection) {
			if row.Find("td").Length() > 1 {
				filename := row.Find("td").First().Text()
				if !strings.Contains(strings.ToLower(filename), query) {
					t.Errorf("filename %q does not contain query %q", filename, query)
				}

				matchingRows++
			}
		})

		if matchingRows == 0 {
			t.Error("expected at least one matching row, got none")
		}

		if matchingRows >= totalRows {
			t.Errorf("expected filtered rows (%d) to be fewer than total rows (%d)", matchingRows, totalRows)
		}
	})

	t.Run("sort parameter is respected", func(t *testing.T) {
		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/admin/documents?sort=filename&dir=asc", nil,
		)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}
	})
}

func TestAdminDocumentsSortOrder(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := testSetup(t, context.Background())

	t.Run("filename ascending is ordered", func(t *testing.T) {
		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/admin/documents?sort=filename&dir=asc", nil,
		)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		var filenames []string

		doc.Find("table.admin-table tbody tr td:first-child").Each(func(_ int, sel *goquery.Selection) {
			name := strings.TrimSpace(sel.Text())
			if name != "" {
				filenames = append(filenames, name)
			}
		})

		if len(filenames) < 2 {
			t.Fatalf("expected at least 2 filenames to verify sort, got %d", len(filenames))
		}

		for i := 1; i < len(filenames); i++ {
			if filenames[i-1] > filenames[i] {
				t.Errorf("filenames not sorted ascending: %q > %q", filenames[i-1], filenames[i])
			}
		}
	})

	t.Run("filename descending is ordered", func(t *testing.T) {
		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/admin/documents?sort=filename&dir=desc", nil,
		)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		var filenames []string

		doc.Find("table.admin-table tbody tr td:first-child").Each(func(_ int, sel *goquery.Selection) {
			name := strings.TrimSpace(sel.Text())
			if name != "" {
				filenames = append(filenames, name)
			}
		})

		if len(filenames) < 2 {
			t.Fatalf("expected at least 2 filenames to verify sort, got %d", len(filenames))
		}

		for i := 1; i < len(filenames); i++ {
			if filenames[i-1] < filenames[i] {
				t.Errorf("filenames not sorted descending: %q < %q", filenames[i-1], filenames[i])
			}
		}
	})

	t.Run("modified date sort returns 200", func(t *testing.T) {
		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/admin/documents?sort=modified&dir=desc", nil,
		)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}
	})
}

func TestAdminDocumentsSortByModified(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := testSetup(t, context.Background())

	t.Run("modified ascending is ordered", func(t *testing.T) {
		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet,
			"/admin/documents?sort=modified&dir=asc", nil,
		)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		var dates []string

		doc.Find("table.admin-table tbody tr").Each(func(_ int, row *goquery.Selection) {
			date := strings.TrimSpace(row.Find("td").Eq(2).Text())
			if date != "" {
				dates = append(dates, date)
			}
		})

		if len(dates) < 2 {
			t.Fatalf("expected at least 2 dates to verify sort, got %d", len(dates))
		}

		for i := 1; i < len(dates); i++ {
			if dates[i-1] > dates[i] {
				t.Errorf("dates not sorted ascending: %q > %q", dates[i-1], dates[i])
			}
		}
	})

	t.Run("modified descending is ordered", func(t *testing.T) {
		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet,
			"/admin/documents?sort=modified&dir=desc", nil,
		)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		var dates []string

		doc.Find("table.admin-table tbody tr").Each(func(_ int, row *goquery.Selection) {
			date := strings.TrimSpace(row.Find("td").Eq(2).Text())
			if date != "" {
				dates = append(dates, date)
			}
		})

		if len(dates) < 2 {
			t.Fatalf("expected at least 2 dates to verify sort, got %d", len(dates))
		}

		for i := 1; i < len(dates); i++ {
			if dates[i-1] < dates[i] {
				t.Errorf("dates not sorted descending: %q < %q", dates[i-1], dates[i])
			}
		}
	})
}

func TestAdminDocumentsFilters(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := testSetup(t, context.Background())

	// rowsFor returns the Type column of every listed document.
	rowsFor := func(t *testing.T, query string) []string {
		t.Helper()

		req := httptest.NewRequestWithContext(
			context.Background(), http.MethodGet, "/admin/documents"+query, nil,
		)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}

		doc, err := goquery.NewDocumentFromReader(rec.Body)
		if err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		var types []string

		doc.Find("table.admin-table tbody tr").Each(func(_ int, row *goquery.Selection) {
			// Skip the "No documents found." placeholder row.
			if row.Find(".admin-table-empty").Length() > 0 {
				return
			}

			types = append(types, strings.TrimSpace(row.Find("td").Eq(1).Text()))
		})

		return types
	}

	unfiltered := rowsFor(t, "")
	if len(unfiltered) < 2 {
		t.Fatalf("need at least 2 documents to test filtering, got %d", len(unfiltered))
	}

	t.Run("type filter returns only that type", func(t *testing.T) {
		types := rowsFor(t, "?type=notes")

		if len(types) == 0 {
			t.Fatal("expected at least one note")
		}

		for _, got := range types {
			if got != "Notes" {
				t.Errorf("expected only notes, got %q", got)
			}
		}

		if len(types) >= len(unfiltered) {
			t.Error("expected the type filter to narrow the list")
		}
	})

	// An unknown type is ignored rather than silently hiding everything.
	t.Run("unknown type is ignored", func(t *testing.T) {
		if got := len(rowsFor(t, "?type=nonsense")); got != len(unfiltered) {
			t.Errorf("expected all %d documents, got %d", len(unfiltered), got)
		}
	})

	t.Run("future date range excludes everything", func(t *testing.T) {
		if got := len(rowsFor(t, "?from=2999-01-01")); got != 0 {
			t.Errorf("expected no documents modified after 2999, got %d", got)
		}
	})

	// A malformed date must not be treated as a filter that matches nothing.
	t.Run("unparseable date is ignored", func(t *testing.T) {
		if got := len(rowsFor(t, "?from=not-a-date")); got != len(unfiltered) {
			t.Errorf("expected all %d documents, got %d", len(unfiltered), got)
		}
	})

	t.Run("filters survive sorting links", func(t *testing.T) {
		types := rowsFor(t, "?type=notes&sort=modified&dir=desc")
		for _, got := range types {
			if got != "Notes" {
				t.Errorf("expected filter to persist through sorting, got %q", got)
			}
		}
	})
}

func TestListAllDocuments(t *testing.T) {
	s := testSetup(t, context.Background())

	t.Run("returns documents from all content types", func(t *testing.T) {
		docs, err := web.ListAllDocuments(context.Background(), *s)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(docs) == 0 {
			t.Error("expected documents, got none")
		}

		// Check that multiple doc types are represented
		types := make(map[string]bool)
		for _, d := range docs {
			types[d.DocType] = true
		}

		if len(types) < 2 {
			t.Errorf("expected documents from multiple types, got: %v", types)
		}
	})

	t.Run("lists a document's two files once", func(t *testing.T) {
		s, _ := seedDocument(t, "paired")

		docs, err := web.ListAllDocuments(t.Context(), *s)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(docs) != 1 || docs[0].Key != "notes/paired.yaml" || docs[0].Filename != "paired" {
			t.Errorf("expected one entry for the pair, got %+v", docs)
		}
	})
}

func TestAdminDocumentsShowsDrafts(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := editableStorage(t)

	for _, key := range editableDocuments() {
		_, form := openEditor(t, s, key)
		form.Set("draft", "true")
		saveEdit(t, s, form)
	}

	total, err := web.ListAllDocuments(t.Context(), *s)
	if err != nil {
		t.Fatalf("failed to list documents: %v", err)
	}

	drafts := len(editableDocuments())

	for show, want := range map[string]struct{ rows, marked int }{
		"drafts": {drafts, drafts}, "published": {len(total) - drafts, 0},
		"": {len(total), drafts}, "nonsense": {len(total), drafts},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents?show="+show, nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		page := parsePage(t, rec)
		rows, marked := page.Find("table.admin-table tbody tr").Length(), page.Find("table.admin-table .draft-badge").Length()

		if rows != want.rows || marked != want.marked {
			t.Errorf("show=%q: %d rows with %d marked, want %d with %d", show, rows, marked, want.rows, want.marked)
		}
	}
}

func TestAdminDocumentsFiltersByTag(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := storagetest.New(t, t.TempDir())

	for key, tags := range map[string]string{
		"notes/one.yaml": "[go, htmx]", "projects/two.yaml": "[go]", "letters/three.yaml": "[family]",
		"notes/four.yaml": "[]",
	} {
		err := s.WriteFile(t.Context(), key, []byte("title: T\ntags: "+tags+"\n"))
		if err != nil {
			t.Fatalf("failed to write %s: %v", key, err)
		}
	}

	all := []string{"notes/four.yaml", "notes/one.yaml", "letters/three.yaml", "projects/two.yaml"}

	for query, want := range map[string]struct {
		rows    []string
		options string
	}{
		"":                     {all, "All tags, go (2), family (1), htmx (1)"},
		"?tag=go":              {[]string{"notes/one.yaml", "projects/two.yaml"}, "All tags, go (2), family (1), htmx (1)"},
		"?tag=go&type=notes":   {[]string{"notes/one.yaml"}, "All tags, go (1), htmx (1)"},
		"?tag=go&type=letters": {nil, "All tags, family (1), go (0)"},
		"?tag=nonsense":        {all, "All tags, go (2), family (1), htmx (1)"},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents"+query, nil)
		rec := httptest.NewRecorder()

		addAuthCookie(req)
		web.AdminDocumentsPageHandler(rec, req, *s, a)

		page := parsePage(t, rec)
		key := func(_ int, sel *goquery.Selection) string { return sel.AttrOr("value", "") }
		text := func(_ int, sel *goquery.Selection) string { return strings.Join(strings.Fields(sel.Text()), " ") }

		if rows := page.Find(`form[action="/download"] [name=key]`).Map(key); !slices.Equal(rows, want.rows) {
			t.Errorf("%q lists %v, want %v", query, rows, want.rows)
		}

		if options := strings.Join(page.Find("#documents-tag option").Map(text), ", "); options != want.options {
			t.Errorf("%q offers %q, want %q", query, options, want.options)
		}

		link := page.Find("th a").First().AttrOr("href", "")
		if got, want := strings.Contains(link, "tag=go"), strings.Contains(query, "tag=go"); got != want {
			t.Errorf("%q: sorting keeps the tag = %t, want %t", query, got, want)
		}
	}
}

func TestAdminDocumentsShowsTags(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := storagetest.New(t, t.TempDir())

	err := s.WriteFile(t.Context(), "notes/one.yaml", []byte("title: T\ntags: [go, htmx]\n"))
	if err != nil {
		t.Fatalf("failed to write the note: %v", err)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents", nil)
	rec := httptest.NewRecorder()

	addAuthCookie(req)
	web.AdminDocumentsPageHandler(rec, req, *s, a)

	if got := parsePage(t, rec).Find(".admin-table-tags").Text(); got != "go, htmx" {
		t.Errorf("tags = %q, want %q", got, "go, htmx")
	}
}

func TestDeletingKeepsTheFilters(t *testing.T) {
	a, addAuthCookie := testAuthentication(t)
	s := storagetest.New(t, t.TempDir())

	for key, tag := range map[string]string{
		"notes/a-first.yaml": "go", "notes/a-second.yaml": "go", "notes/a-third.yaml": "htmx",
		"notes/b-fourth.yaml": "go", "projects/a-fifth.yaml": "go",
	} {
		err := s.WriteFile(t.Context(), key, []byte("title: T\ndraft: true\ntags: ["+tag+"]\n"))
		if err != nil {
			t.Fatalf("failed to write %s: %v", key, err)
		}
	}

	filters := "?q=a-&type=notes&show=drafts&tag=go&from=2020-01-01&to=2099-01-01&sort=modified&dir=desc"
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/documents"+filters, nil)
	rec := httptest.NewRecorder()

	addAuthCookie(req)
	web.AdminDocumentsPageHandler(rec, req, *s, a)

	before := parsePage(t, rec)
	form := before.Find(`form[hx-post]:has([value="notes/a-first.yaml"])`)

	req = deleteRequest(t, "notes/a-first.yaml")
	req.URL = parseURL(t, form.AttrOr("hx-post", ""))
	rec = httptest.NewRecorder()

	addAuthCookie(req)
	web.DeleteDocumentHandler(rec, req, *s, a)

	after := parsePage(t, rec)
	key := func(_ int, sel *goquery.Selection) string { return sel.AttrOr("value", "") }

	rows := after.Find(`form[action="/download"] [name=key]`).Map(key)
	if want := []string{"notes/a-second.yaml"}; !slices.Equal(rows, want) {
		t.Errorf("after deleting, the table lists %v, want %v", rows, want)
	}

	fields := ".admin-search-form input, .admin-search-form option[selected]"
	if got, want := after.Find(fields).Map(key), before.Find(fields).Map(key); !slices.Equal(got, want) {
		t.Errorf("after deleting, the filters are %v, want %v", got, want)
	}
}

func parseURL(t *testing.T, raw string) *url.URL {
	t.Helper()

	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("failed to parse %q: %v", raw, err)
	}

	return parsed
}
