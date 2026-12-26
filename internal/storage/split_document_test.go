package storage_test

import (
	"testing"
	"timterests/internal/storage"
)

func TestSplitDocument(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ raw, saved, subtitle, body string }{
		"subtitle under the title":         {"# T\n## Sub\n\nBody", "", "Sub", "Body"},
		"subtitle after a blank line":      {"# T\n\n## Sub\n\nBody", "Sub", "Sub", "Body"},
		"section heading after a blank":    {"# T\n\n## Section\n\nBody", "Sub", "Sub", "## Section\n\nBody"},
		"no subtitle":                      {"# T\n\nBody", "", "", "Body"},
		"no title":                         {"Body", "Sub", "Sub", "Body"},
		"no body":                          {"# T\n## Sub\n\n", "Sub", "Sub", ""},
		"empty":                            {"", "", "", ""},
		"later headings stay in the body":  {"# T\n## Sub\n\nOne\n\n## Two", "Sub", "Sub", "One\n\n## Two"},
		"line endings from another system": {"# T\r\n## Sub\r\n\r\nBody", "", "Sub", "Body"},
	} {
		subtitle, body := storage.SplitDocument(tc.raw, tc.saved)
		if subtitle != tc.subtitle || body != tc.body {
			t.Errorf("%s: got %q and %q, want %q and %q", name, subtitle, body, tc.subtitle, tc.body)
		}
	}
}

func TestSavingAgainChangesNothing(t *testing.T) {
	t.Parallel()

	for _, subtitle := range []string{"It's a \"subtitle\"", ""} {
		body := "## A section\n\nTim's \"quotes\" & <b>tags</b>\n\n```go\nif a < b && c {\n```"
		first := string(storage.MarkdownBody("Tim's title", subtitle, body))

		gotSubtitle, gotBody := storage.SplitDocument(first, subtitle)
		if second := string(storage.MarkdownBody("Tim's title", gotSubtitle, gotBody)); second != first {
			t.Errorf("second save = %q, want %q", second, first)
		}
	}
}
