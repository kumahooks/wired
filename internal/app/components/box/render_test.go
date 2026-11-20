package box

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestRenderBottomBorderEmptyTexts(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "", renderBottomBorder(nil, LeftToRight, 100), "no texts must render no bottom border")
	assert.Equal(t, "", renderBottomBorder([]string{}, RightToLeft, 100), "no texts must render no bottom border")
}

func TestRenderBottomBorderTooNarrowForAnyText(t *testing.T) {
	t.Parallel()

	assert.Equal(
		t,
		"",
		renderBottomBorder([]string{"album"}, LeftToRight, 2),
		"an edge narrower than one text must render no bottom border",
	)
	assert.Equal(
		t,
		"",
		renderBottomBorder([]string{"album"}, RightToLeft, 2),
		"an edge narrower than one text must render no bottom border",
	)
}

func TestRenderBottomBorderTextBoundaryFit(t *testing.T) {
	t.Parallel()

	// "album" (5) + edges (2) + min left (1) + min right (1) = 9.
	assert.NotEqual(t, "", renderBottomBorder([]string{"album"}, LeftToRight, 9), "a text fitting exactly must render")
	assert.Equal(
		t,
		"",
		renderBottomBorder([]string{"album"}, LeftToRight, 8),
		"a text one column short must be dropped entirely",
	)
}

func TestRenderBottomBorderANSITextWidthCountsDisplayColumns(t *testing.T) {
	t.Parallel()

	rendered := renderBottomBorder([]string{"\x1b[31mred\x1b[m"}, LeftToRight, 12)
	assert.Equal(
		t,
		12,
		ansi.StringWidth(rendered),
		"ANSI-encoded texts must not break the edge width, rendered=%q",
		rendered,
	)
	assert.Contains(t, ansi.Strip(rendered), "red")
}

func TestRenderSweepBorderWidthInvariant(t *testing.T) {
	t.Parallel()

	// for any width where the bottom border renders, its total width must equal the box width exactly.
	texts := []string{"a", "bb", "cccccccc", "dd", "e"}
	for _, direction := range []Direction{LeftToRight, RightToLeft} {
		for width := 3; width <= 200; width++ {
			rendered := renderBottomBorder(texts, direction, width)
			if rendered == "" {
				continue
			}

			assert.Equal(
				t,
				width,
				ansi.StringWidth(rendered),
				"direction=%d width=%d rendered=%q",
				direction,
				width,
				rendered,
			)
		}
	}
}

func TestRenderSweepSingleTextWidthInvariant(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"abc", "日本語", "🎸x", ""} {
		for width := 1; width <= 60; width++ {
			rendered := renderBottomBorder([]string{text}, LeftToRight, width)
			if rendered == "" {
				continue
			}

			assert.Equal(t, width, ansi.StringWidth(rendered), "text=%q width=%d rendered=%q", text, width, rendered)
		}
	}
}
