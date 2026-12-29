package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"timterests/cmd/web"
	"timterests/internal/model"
	"timterests/internal/sections"

	"github.com/PuerkitoBio/goquery"
	"github.com/a-h/templ"
)

func TestRobotsHandler(t *testing.T) {
	t.Setenv("SITE_URL", "https://example.com")

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/robots.txt", nil)
	rec := httptest.NewRecorder()

	web.RobotsHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()

	for _, want := range []string{
		"User-agent: *",
		"Disallow: /admin",
		"Disallow: /writer",
		"Disallow: /login",
		"Disallow: /download",
		"Sitemap: https://example.com/sitemap.xml",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("robots.txt missing %q", want)
		}
	}
}

// structuredData parses the JSON-LD script that component renders.
func structuredData(t *testing.T, component templ.Component) map[string]any {
	t.Helper()

	var buf bytes.Buffer

	err := component.Render(context.Background(), &buf)
	if err != nil {
		t.Fatalf("failed to render page: %v", err)
	}

	doc, err := goquery.NewDocumentFromReader(&buf)
	if err != nil {
		t.Fatalf("failed to parse page: %v", err)
	}

	var data map[string]any

	err = json.Unmarshal([]byte(doc.Find(`script[type="application/ld+json"]`).Text()), &data)
	if err != nil {
		t.Fatalf("structured data is not valid JSON: %v", err)
	}

	return data
}

func TestStructuredDataParses(t *testing.T) {
	home := structuredData(t, web.Base("home"))
	if home["@type"] != "Organization" {
		t.Errorf("expected home @type Organization, got %v", home["@type"])
	}

	note := model.Note{Document: model.Document{Title: `Quotes "and" </script> tags`}}

	data := structuredData(t, web.NotePage(note, model.DisplayContent{}, model.Project{}, model.Note{}, model.Note{}))
	if data["@type"] != "Article" || data["headline"] != note.Title {
		t.Errorf("unexpected note structured data: %v", data)
	}
}

func TestSitemapHandler(t *testing.T) {
	s := testSetup(t, context.Background())
	t.Setenv("SITE_URL", "https://example.com")

	ctx := sections.WithSettings(context.Background(), sections.Settings{
		"notes": sections.Public, "projects": sections.Public, "reading-list": sections.Public,
	})
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/sitemap.xml", nil)
	rec := httptest.NewRecorder()

	web.SitemapHandler(rec, req, *s)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/xml") {
		t.Errorf("expected XML content type, got %q", ct)
	}

	var result struct {
		XMLName xml.Name `xml:"urlset"`
		URLs    []struct {
			Loc string `xml:"loc"`
		} `xml:"url"`
	}

	err := xml.Unmarshal(rec.Body.Bytes(), &result)
	if err != nil {
		t.Fatalf("failed to parse sitemap XML: %v", err)
	}

	if len(result.URLs) < 5 {
		t.Errorf("expected at least 5 URLs in sitemap (static pages), got %d", len(result.URLs))
	}

	hasRoot := false

	for _, u := range result.URLs {
		if u.Loc == "https://example.com/" {
			hasRoot = true
		}
	}

	if !hasRoot {
		t.Error("sitemap missing root URL")
	}
}

func TestMetaTagsRendered(t *testing.T) {
	s := testSetup(t, context.Background())
	t.Setenv("SITE_URL", "https://example.com")

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/notes", nil)
	rec := httptest.NewRecorder()

	web.NotesPageHandler(rec, req, *s, "", "")

	body := rec.Body.String()

	for _, want := range []string{
		`name="description"`,
		`property="og:title"`,
		`property="og:description"`,
		`property="og:type"`,
		`property="og:image"`,
		`name="twitter:card"`,
		`name="twitter:title"`,
		`rel="canonical"`,
		`href="https://example.com/notes"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("notes page missing meta tag containing %q", want)
		}
	}
}
