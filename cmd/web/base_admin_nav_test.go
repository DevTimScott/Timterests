package web_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"timterests/cmd/web"
	"timterests/internal/auth"
	"timterests/internal/sections"

	"github.com/PuerkitoBio/goquery"
)

// adminLinks select the controls that only appear in the nav on admin pages.
func adminLinks() []string {
	return []string{`a[href="/admin/documents"]`, `form[hx-post="/logout"]`}
}

// renderBaseHTML renders Base for activePage and returns the raw HTML.
func renderBaseHTML(t *testing.T, ctx context.Context, activePage string) []byte {
	t.Helper()

	var buf bytes.Buffer

	err := web.Base(activePage).Render(ctx, &buf)
	if err != nil {
		t.Fatalf("failed to render base: %v", err)
	}

	return buf.Bytes()
}

// renderBase renders Base for activePage and parses it.
func renderBase(t *testing.T, ctx context.Context, activePage string) *goquery.Document {
	t.Helper()

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(renderBaseHTML(t, ctx, activePage)))
	if err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	return doc
}

// Public pages must not change for a signed-in admin, or the edge cache would serve one to the other.
func TestBasePublicPageIgnoresAuth(t *testing.T) {
	ctx := sections.WithSettings(context.Background(), sections.Settings{"notes": sections.Public})
	signedOut := renderBaseHTML(t, ctx, "home")
	signedIn := renderBaseHTML(t, auth.WithAuthenticated(ctx, true), "home")

	if !bytes.Equal(signedOut, signedIn) {
		t.Error("expected a public page to render the same for a signed-in admin")
	}
}

func TestBaseHidesAdminLinksOnPublicPages(t *testing.T) {
	doc := renderBase(t, auth.WithAuthenticated(context.Background(), true), "home")

	for _, selector := range adminLinks() {
		if doc.Find(selector).Length() != 0 {
			t.Errorf("%s must not be on a public page", selector)
		}
	}
}

func TestBaseShowsAdminLinksOnAdminPages(t *testing.T) {
	for _, page := range []string{"admin", "letters"} {
		doc := renderBase(t, context.Background(), page)

		for _, selector := range adminLinks() {
			if doc.Find(selector).Length() == 0 {
				t.Errorf("expected %s on the %s page", selector, page)
			}
		}
	}
}

func TestBaseAlwaysLinksAdmin(t *testing.T) {
	ctx := sections.WithSettings(context.Background(), sections.Settings{"notes": sections.Public})
	doc := renderBase(t, ctx, "home")

	if doc.Find(`footer a[href="/admin"]`).Length() == 0 {
		t.Error("expected the footer to link /admin on a public page")
	}
}

func TestBaseLinksPortfolio(t *testing.T) {
	t.Setenv("PORTFOLIO_URL", "https://portfolio.example")

	ctx := sections.WithSettings(context.Background(), sections.Settings{"notes": sections.Public})

	if renderBase(t, ctx, "home").Find(`.footer-nav a[href="https://portfolio.example"]`).Length() != 1 {
		t.Error("expected the footer to link the portfolio")
	}
}

// Nav links are boosted, and sign-out posts through htmx so the request carries its body hash.
func TestBaseBoostsNavigation(t *testing.T) {
	doc := renderBase(t, context.Background(), "admin")

	if boost, _ := doc.Find("nav.nav-header").Attr("hx-boost"); boost != "true" {
		t.Errorf("expected the main nav to be boosted, got hx-boost=%q", boost)
	}

	if doc.Find(`form[hx-post="/logout"]`).Length() == 0 {
		t.Error("expected sign-out to post through htmx")
	}

	if doc.Find(`form[method="post"], form[method="POST"]`).Length() != 0 {
		t.Error("expected no plain POST forms, which can't send the body hash")
	}
}

func TestAuthIsAdminDefaultsFalse(t *testing.T) {
	if auth.IsAdmin(context.Background()) {
		t.Error("expected IsAdmin to be false without a stored value")
	}

	// A non-bool value must not be mistaken for permission.
	//nolint:staticcheck // deliberately storing the wrong type to prove it is ignored
	ctx := context.WithValue(context.Background(), "some-other-key", true)
	if auth.IsAdmin(ctx) {
		t.Error("expected IsAdmin to ignore unrelated context values")
	}
}

func TestAuthContextRoundTrip(t *testing.T) {
	req := httptest.NewRequestWithContext(
		auth.WithAuthenticated(context.Background(), true),
		http.MethodGet, "/", nil,
	)

	if !auth.IsAdmin(req.Context()) {
		t.Error("expected the stored auth state to survive on the request context")
	}
}

// The banner must start hidden: public pages are cached, so a script decides who sees it.
func TestBaseAsksBeforeUsingAnalytics(t *testing.T) {
	const controls = `.consent-banner, .consent-open, script[src="/assets/js/analytics.js"]`

	t.Setenv("GA_MEASUREMENT_ID", "")

	if got := renderBase(t, context.Background(), "home").Find(controls).Length(); got != 0 {
		t.Errorf("expected no analytics without an ID, found %d parts", got)
	}

	t.Setenv("GA_MEASUREMENT_ID", "G-TEST")

	doc := renderBase(t, context.Background(), "home")
	if got := doc.Find(controls).Length(); got != 3 {
		t.Errorf("expected the banner, its footer button and its script, found %d parts", got)
	}

	banner := doc.Find(`.consent-banner[hidden][data-analytics-id="G-TEST"]`)
	if banner.Find(`[data-consent="yes"]`).Length() != 1 || banner.Find(`[data-consent="no"]`).Length() != 1 {
		t.Error("expected a hidden banner with the ID and both answers")
	}

	if doc.Find(`script[src*="googletagmanager"]`).Length() != 0 {
		t.Error("expected the page not to load Google Analytics before the visitor answers")
	}
}
