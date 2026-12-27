package server_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"timterests/internal/sections"
)

// visit serves a route such as "GET /notes" to a request carrying the given cookies.
func visit(t *testing.T, handler http.Handler, route string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	method, path, _ := strings.Cut(route, " ")
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)

	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestViewingAsVisitorMatchesAVisitor(t *testing.T) {
	routes := append(protectedRoutes(),
		"GET /", "GET /home", "GET /rss.xml", "GET /sitemap.xml", "GET /login", "GET /nowhere")

	for _, name := range sections.Names() {
		routes = append(routes, "GET /"+name, "GET /"+name+"/list", "GET /"+name+"/secret-plan", "GET /"+name+"?show=drafts")
	}

	visitorView := &http.Cookie{Name: "view_as_visitor", Value: "true"}

	for name, handler := range map[string]http.Handler{
		"public sections": newServerWithDrafts(t, nil),
		"hidden sections": newServerWithSettings(t, ""),
	} {
		for _, route := range routes {
			visitor := visit(t, handler, route)
			admin := visit(t, handler, route, adminCookie(t), visitorView)

			if admin.Code != visitor.Code || !reflect.DeepEqual(admin.Header(), visitor.Header()) ||
				admin.Body.String() != visitor.Body.String() {
				t.Errorf("%s with %s: an admin viewing as a visitor got %d, not the visitor's page (%d)",
					route, name, admin.Code, visitor.Code)
			}
		}
	}
}
