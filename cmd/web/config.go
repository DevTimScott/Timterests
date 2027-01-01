package web

import "os"

// SiteConfig holds site identity values read from environment variables.
// Defaults match the original hardcoded Timterests values.
type SiteConfig struct {
	Name           string // SITE_NAME
	Subtitle       string // SITE_SUBTITLE
	AuthorName     string // AUTHOR_NAME
	URL            string // SITE_URL
	Description    string // SITE_DESCRIPTION
	RepoURL        string // REPO_URL
	PortfolioURL   string // PORTFOLIO_URL
	FontAwesomeKit string // FONTAWESOME_KIT_ID
	AnalyticsID    string // GA_MEASUREMENT_ID; empty turns analytics off
}

// Site returns the current site configuration from environment variables.
func Site() SiteConfig {
	return SiteConfig{
		Name:           envOr("SITE_NAME", "Timterests"),
		Subtitle:       envOr("SITE_SUBTITLE", "Tim's interests"),
		AuthorName:     envOr("AUTHOR_NAME", "Tim Scott"),
		URL:            envOr("SITE_URL", "https://timterests.com"),
		Description: envOr("SITE_DESCRIPTION",
			"Tim Scott's personal site — notes, projects, and a curated reading list."),
		RepoURL:        envOr("REPO_URL", "https://github.com/DevTimScott/timterests"),
		PortfolioURL:   envOr("PORTFOLIO_URL", "https://timscott.dev"),
		FontAwesomeKit: envOr("FONTAWESOME_KIT_ID", "3453ab8a44"),
		AnalyticsID:    os.Getenv("GA_MEASUREMENT_ID"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
