package components_test

import (
	"testing"

	"timterests/cmd/web/components"
)

func TestLineArt(t *testing.T) {
	t.Parallel()

	first := render(t, components.LineArt("go-first-project", 1))

	if again := render(t, components.LineArt("go-first-project", 1)); again != first {
		t.Error("expected the same note to keep the same drawing")
	}

	if other := render(t, components.LineArt("react-orthodoxy", 1)); other == first {
		t.Error("expected different notes to get different drawings")
	}

	if next := render(t, components.LineArt("go-first-project", 2)); next == first {
		t.Error("expected neighbouring numbers to get different kinds of drawing")
	}
}
