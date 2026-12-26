package components_test

import (
	"strings"
	"testing"

	"timterests/cmd/web/components"
)

func TestTagLinks(t *testing.T) {
	html := render(t, components.TagLinks("/notes", []string{"C# & Go", "AWS"}))

	for _, want := range []string{`href="/notes?tag=C%23+%26+Go"`, `href="/notes?tag=AWS"`} {
		if !strings.Contains(html, want) {
			t.Errorf("TagLinks missing %q in %s", want, html)
		}
	}
}

func TestFilterSelect(t *testing.T) {
	options := []components.FilterOption{{Value: "go", Label: "Go", Count: 12}, {Value: "aws", Label: "AWS", Count: 3}}
	html := render(t, components.FilterSelect("tag", "Tag", options, "aws"))

	for _, want := range []string{`name="tag"`, `<option value="">All</option>`, "Go (12)", `value="aws" selected`} {
		if !strings.Contains(html, want) {
			t.Errorf("FilterSelect missing %q in %s", want, html)
		}
	}

	if got := strings.Count(html, " selected"); got != 1 {
		t.Errorf("expected 1 selected option, got %d", got)
	}
}

func TestFilterTags(t *testing.T) {
	t.Parallel()

	t.Run("renders all tag options plus All", func(t *testing.T) {
		t.Parallel()

		html := render(t, components.FilterTags("/notes", []string{"go", "rust", "python"}))

		for _, want := range []string{
			"filter-select",
			`value="all"`,
			"All",
			`value="go"`,
			`value="rust"`,
			`value="python"`,
			`hx-get="/notes"`,
			`name="tag"`,
		} {
			if !strings.Contains(html, want) {
				t.Errorf("FilterTags missing %q", want)
			}
		}
	})

	t.Run("empty tags renders only All option", func(t *testing.T) {
		t.Parallel()

		html := render(t, components.FilterTags("/x", nil))

		if !strings.Contains(html, "All") {
			t.Error("expected All option")
		}

		if count := strings.Count(html, "<option"); count != 1 {
			t.Errorf("expected 1 option element, got %d", count)
		}
	})
}

// activeDesign returns which design button has the "active" class by splitting
// the rendered HTML on "<button" boundaries and checking each section.
func activeDesign(html string) string {
	for section := range strings.SplitSeq(html, "<button") {
		if !strings.Contains(section, "active") {
			continue
		}

		for _, design := range []string{"list", "grid", "links"} {
			if strings.Contains(section, `"design": "`+design+`"`) {
				return design
			}
		}
	}

	return ""
}

func TestFilterDesign(t *testing.T) {
	t.Parallel()

	t.Run("list design is active by default", func(t *testing.T) {
		t.Parallel()

		html := render(t, components.FilterDesign("/notes", "list"))

		if !strings.Contains(html, "view-options") {
			t.Error("expected view-options container")
		}

		buttons := strings.Count(html, "view-btn")
		if buttons < 3 {
			t.Errorf("expected at least 3 view-btn references, got %d", buttons)
		}

		if got := activeDesign(html); got != "list" {
			t.Errorf("expected list button to be active, got %q", got)
		}
	})

	t.Run("empty design defaults to list active", func(t *testing.T) {
		t.Parallel()

		html := render(t, components.FilterDesign("/notes", ""))

		if !strings.Contains(html, `"design": "list"`) {
			t.Error("expected list design hx-vals")
		}

		if !strings.Contains(html, `"design": "grid"`) {
			t.Error("expected grid design hx-vals")
		}

		if got := activeDesign(html); got != "list" {
			t.Errorf("expected list button to be active for empty design, got %q", got)
		}
	})

	t.Run("grid design renders grid button active", func(t *testing.T) {
		t.Parallel()

		html := render(t, components.FilterDesign("/projects", "grid"))

		if !strings.Contains(html, `hx-get="/projects"`) {
			t.Error("expected hx-get for projects")
		}

		if got := activeDesign(html); got != "grid" {
			t.Errorf("expected grid button to be active, got %q", got)
		}
	})

	t.Run("links design renders links button active", func(t *testing.T) {
		t.Parallel()

		html := render(t, components.FilterDesign("/reading-list", "links"))

		if !strings.Contains(html, `hx-get="/reading-list"`) {
			t.Error("expected hx-get for reading-list")
		}

		if got := activeDesign(html); got != "links" {
			t.Errorf("expected links button to be active, got %q", got)
		}
	})
}
