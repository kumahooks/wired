package card

import (
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

func newTestModel() *Model {
	model := New()
	model.SetRows([]Row{
		{Text: "Autechre"},
		{Text: "Aphex Twin"},
	})

	return model
}

// newScrollingTestModel seeds five rows so a window of four rows can hold or scroll against the fixture texts.
func newScrollingTestModel() *Model {
	model := New()
	model.SetRows([]Row{
		{Text: "one"},
		{Text: "two"},
		{Text: "three"},
		{Text: "four"},
		{Text: "five"},
	})

	return model
}

// visibleRows returns the fixture rows present in the rendered output, so tests can read the window's position.
func visibleRows(rendered string) []string {
	rows := []string{}
	for _, row := range []string{"one", "two", "three", "four", "five"} {
		if strings.Contains(rendered, row) {
			rows = append(rows, row)
		}
	}

	return rows
}

func TestRenderEmpty(t *testing.T) {
	t.Parallel()

	model := New()

	testutil.AssertSnapshot(t, "render_empty", model.Render(22, 6))
}

func TestRenderWithRows(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{
		{Text: "Autechre"},
		{Text: "Aphex Twin"},
		{Text: "Boards of Canada"},
	})

	testutil.AssertSnapshot(t, "render_with_rows", model.Render(22, 7))
}

func TestRenderWithTitle(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetBottomTexts([]string{"artist"}, RightToLeft)

	testutil.AssertSnapshot(t, "render_with_title", model.Render(22, 6))
}

func TestRenderFocused(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetFocused(true)

	testutil.AssertSnapshot(t, "render_focused", model.Render(22, 6))
}

func TestRenderNarrow(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "Autechre"}})

	testutil.AssertSnapshot(t, "render_narrow", model.Render(8, 5))
}

func TestRenderTitleTooWide(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "Autechre"}})
	model.SetBottomTexts([]string{"a title far too long to fit"}, LeftToRight)

	testutil.AssertSnapshot(t, "render_title_too_wide", model.Render(22, 6))
}

func TestRenderTinyDimensions(t *testing.T) {
	t.Parallel()

	// widths/heights below the border footprint exercise the negative inner-size path in lipgloss.
	for name, dimensions := range map[string][2]int{
		"zero_width_height":    {0, 0},
		"width_one":            {1, 5},
		"width_equals_border":  {2, 5},
		"height_one":           {22, 1},
		"height_equals_border": {22, 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model := newTestModel()
			model.SetBottomTexts([]string{"artist"}, LeftToRight)

			rendered := model.Render(dimensions[0], dimensions[1])
			assert.NotEmpty(t, rendered, "even a degenerate size must render something")
		})
	}
}

func TestRenderTitleExactFit(t *testing.T) {
	t.Parallel()

	// "artist" needs 6 columns + 2 edges + 2 min border chars = 10, so width 12 leaves exactly minLeft(1)+minRight(1) around it.
	model := New()
	model.SetBottomTexts([]string{"artist"}, LeftToRight)

	rendered := testutil.StripANSI(model.Render(12, 3))
	lines := splitLines(rendered)
	assert.Len(t, lines, 3, "render output:\n%s", rendered)
	assert.Equal(t, "╰─┤artist├─╯", lines[2], "render output:\n%s", rendered)
}

func TestRenderTitleOneColumnTooWide(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetBottomTexts([]string{"artist"}, LeftToRight)

	rendered := testutil.StripANSI(model.Render(11, 3))
	assert.NotContains(
		t,
		rendered,
		"┤",
		"a title one column short of fitting must drop entirely, render output:\n%s",
		rendered,
	)
	assert.Contains(t, rendered, "╰", "render output:\n%s", rendered)
}

func TestRenderMultipleTitlesLTRDropsTail(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetBottomTexts([]string{"aaa", "bbb", "cccccccc"}, LeftToRight)

	rendered := testutil.StripANSI(model.Render(22, 3))
	assert.Contains(t, rendered, "┤aaa├", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "┤bbb├", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "cccccccc", "a title that cannot fit must be dropped, render output:\n%s", rendered)
}

func TestRenderMultipleTitlesRTLKeepsFirst(t *testing.T) {
	t.Parallel()

	// RightToLeft fills from the right corner: the first texts in slice order are the ones kept.
	model := newTestModel()
	model.SetBottomTexts([]string{"aaa", "bbb", "cccccccc"}, RightToLeft)

	rendered := testutil.StripANSI(model.Render(22, 3))
	assert.Contains(t, rendered, "┤aaa├", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "┤bbb├", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "cccccccc", "render output:\n%s", rendered)
}

func TestRenderTitleWithWideRunes(t *testing.T) {
	t.Parallel()

	model := New()
	// 日本語 occupies 6 columns but 9 bytes, byte-based math would overflow the edge.
	model.SetBottomTexts([]string{"日本語"}, LeftToRight)

	rendered := testutil.StripANSI(model.Render(14, 3))
	assert.Contains(t, rendered, "┤日本語├", "render output:\n%s", rendered)
	// the edge renders 11 runes but spans 14 display columns, rune count is not the width of a wide-rune line.
	assert.Equal(
		t,
		14,
		ansi.StringWidth(splitLines(rendered)[2]),
		"the bottom edge must stay at the exact card width, render output:\n%s",
		rendered,
	)
}

func TestRenderEmptyTitleText(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetBottomTexts([]string{""}, LeftToRight)

	rendered := testutil.StripANSI(model.Render(22, 3))
	assert.Contains(t, rendered, "┤├", "an empty title must still render its tee gates, render output:\n%s", rendered)
}

func TestRenderRowExactlyFillingInnerWidth(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "abcdefghij"}})

	rendered := testutil.StripANSI(model.Render(12, 3))
	lines := splitLines(rendered)
	assert.Contains(t, lines[1], "abcdefghij", "render output:\n%s", rendered)
}

func TestRenderRowWiderThanInnerWidth(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "abcdefghijklmnop"}})

	rendered := testutil.StripANSI(model.Render(12, 3))
	lines := splitLines(rendered)
	// over-wide rows truncate to the inner width with an ellipsis instead of wrapping and growing the card.
	assert.Len(t, lines, 3, "render output:\n%s", rendered)
	assert.Contains(t, lines[1], "abcdefgh…", "render output:\n%s", rendered)
}

func TestRenderIndentedRowTruncation(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{
		{Text: "abcdefghijklmnop"},
		{Text: "abcdefghijklmnop", Indent: 1},
	})

	rendered := testutil.StripANSI(model.Render(12, 4))
	lines := splitLines(rendered)
	// the indent gutter counts against the truncated width, so the indented row loses two more columns of text.
	assert.Contains(t, lines[1], "abcdefgh…", "render output:\n%s", rendered)
	assert.Contains(t, lines[2], "  abcdef…", "render output:\n%s", rendered)
}

func TestRenderIndentedRow(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{
		{Text: "- Album"},
		{Text: "First Song", Indent: 1},
		{Text: "Second Song", Indent: 1},
	})

	testutil.AssertSnapshot(t, "render_indented_rows", model.Render(24, 6))
}

func TestRenderIndentedRowGutterPosition(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{
		{Text: "- Album"},
		{Text: "First Song", Indent: 1},
	})

	rendered := testutil.StripANSI(model.Render(24, 5))
	lines := splitLines(rendered)
	assert.Contains(t, lines[2], "  First Song", "render output:\n%s", rendered)

	// the border rune is 3 bytes, so the byte offset of the text is the 2 columns of gutter plus the border's bytes.
	assert.Equal(t, 5, strings.Index(lines[2], "First Song"), "render output:\n%s", rendered)
}

func TestRenderStampsHighlightOnlyOnFocusedRow(t *testing.T) {
	t.Parallel()

	// the highlight is stamped at render time from the cursor position, independently of the border's focus color.
	model := New()
	model.SetRows([]Row{
		{Text: "Autechre"},
		{Text: "Aphex Twin"},
	})
	model.SetFocusedRow(0)
	model.SetFocused(true)

	// the focused sequence opens with bold, so "\x1b[1;" anchors it regardless of the theme's colors.
	rendered := model.Render(22, 5)
	assert.Contains(
		t,
		rendered,
		"\x1b[1;",
		"the cursor's row must render with the focused style, render output:\n%s",
		rendered,
	)

	// a deselected cursor renders every row in the normal style.
	model.SetFocusedRow(-1)
	unstampedRendered := model.Render(22, 5)
	assert.NotContains(
		t,
		unstampedRendered,
		"\x1b[1;",
		"a deselected cursor must render every row in the normal style, render output:\n%s",
		unstampedRendered,
	)

	// the cursor governs only styling, so the stripped content must be unaffected by it.
	model.SetFocusedRow(0)
	assert.Equal(
		t,
		testutil.StripANSI(unstampedRendered),
		testutil.StripANSI(model.Render(22, 5)),
		"the cursor must not change the stripped content",
	)
}

func TestRenderUnfocusedCardCursorRenderingIsOptIn(t *testing.T) {
	t.Parallel()

	// an unfocused card by default renders no cursor highlight. with SetAlwaysRenderCursor it renders where its cursor is.
	model := New()
	model.SetRows([]Row{
		{Text: "Autechre"},
		{Text: "Aphex Twin"},
	})
	model.SetFocusedRow(0)

	// the default opt-out: the stored cursor does not render.
	unfocusedRendered := model.Render(22, 5)
	assert.NotContains(
		t,
		unfocusedRendered,
		"\x1b[1;",
		"an unfocused card must not render the cursor's highlight by default, render output:\n%s",
		unfocusedRendered,
	)

	// the opt-in: the cursor's row highlight renders while the card stays unfocused.
	model.SetAlwaysRenderCursor(true)
	assert.Contains(
		t,
		model.Render(22, 5),
		"\x1b[1;",
		"an unfocused card opting into cursor rendering must highlight the cursor's row, render output:\n%s",
		model.Render(22, 5),
	)

	// the stored cursor is never lost either way: focusing the card highlights the same row again.
	model.SetAlwaysRenderCursor(false)
	model.SetFocused(true)
	assert.Contains(
		t,
		model.Render(22, 5),
		"\x1b[1;",
		"focusing the card must highlight the stored cursor's row, render output:\n%s",
		model.Render(22, 5),
	)
}

func TestRenderIndentedRowWithoutSelection(t *testing.T) {
	t.Parallel()

	// a deselected cursor keeps every indented row in its normal style, so no focused sequence may open on it.
	model := New()
	model.SetRows([]Row{
		{Text: "- Album"},
		{Text: "First Song", Indent: 1},
	})
	model.SetFocusedRow(-1)

	rendered := model.Render(24, 5)
	assert.NotContains(
		t,
		rendered,
		"\x1b[1;",
		"a deselected indented row must render in the normal style, render output:\n%s",
		rendered,
	)
}

func TestRenderFocusedRowHighlightExcludesIndentGutter(t *testing.T) {
	t.Parallel()

	// the focused style's background must never stretch over the indent gutter, so the row's SGR sequence opens right
	// after the border glyph, and after the gutter spaces on an indented row.
	model := New()
	model.SetRows([]Row{
		{Text: "- Album"},
		{Text: "First Song", Indent: 1},
	})
	model.SetFocusedRow(1)
	model.SetFocused(true)

	rendered := model.Render(24, 5)

	// the focused sequence opens with bold, so "\x1b[1;" anchors it regardless of the theme's colors.
	assert.NotContains(
		t,
		rendered,
		"│\x1b[m\x1b[1;",
		"the unindented row must not be highlighted while the cursor is elsewhere, render output:\n%s",
		rendered,
	)
	assert.Contains(
		t,
		rendered,
		"│\x1b[m  \x1b[1;",
		"the indented row's highlight must start after the gutter, render output:\n%s",
		rendered,
	)
}

func TestRenderIndentedRowsBottomBorderInteraction(t *testing.T) {
	t.Parallel()

	// regression: an expanded card with indented rows must keep its bottom border texts rendering.
	model := New()
	model.SetRows([]Row{
		{Text: "- Album"},
		{Text: "First Song", Indent: 1},
		{Text: "Second Song", Indent: 1},
	})
	model.SetFocusedRow(0)
	model.SetFocused(true)
	model.SetBottomTexts([]string{"albums"}, RightToLeft)

	rendered := testutil.StripANSI(model.Render(24, 6))
	assert.Contains(t, rendered, "┤albums├", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "  First Song", "render output:\n%s", rendered)
}

func TestRenderFocusedRowStampsAtRenderTime(t *testing.T) {
	t.Parallel()

	// the cursor's row is stamped at render time from plain data rows, so the golden output is identical to the old pre-stamped shape.
	model := New()
	model.SetRows([]Row{
		{Text: "Autechre"},
		{Text: "Aphex Twin"},
	})
	model.SetFocusedRow(0)
	model.SetFocused(true)

	testutil.AssertSnapshot(t, "render_cursor_row_highlight", model.Render(22, 5))
}

func TestRenderRowWithWideRunes(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "日本語テスト"}})

	testutil.AssertSnapshot(t, "render_row_wide_runes", model.Render(16, 4))
}

func TestRenderSweepBorderWidthInvariant(t *testing.T) {
	t.Parallel()

	// the strongest invariant: for any width where the bottom border renders, its total width must equal the card width exactly.
	texts := []string{"a", "bb", "cccccccc", "dd", "e"}
	for _, direction := range []BottomBorderTextsDirection{LeftToRight, RightToLeft} {
		for width := 3; width <= 200; width++ {
			rendered := renderBottomBorder(texts, direction, width)
			if rendered == "" {
				continue
			}

			assert.Equal(t, width, ansi.StringWidth(rendered),
				"direction=%d width=%d rendered=%q", direction, width, rendered)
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

			assert.Equal(t, width, ansi.StringWidth(rendered),
				"text=%q width=%d rendered=%q", text, width, rendered)
		}
	}
}

func TestRenderFocusedRowOutOfRangeDoesNotPanic(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		focusedRow int
	}{
		{name: "negative", focusedRow: -1},
		{name: "past_end", focusedRow: 3},
		{name: "far_past_end", focusedRow: 100},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New()
			model.SetRows([]Row{
				{Text: "Autechre"},
				{Text: "Aphex Twin"},
				{Text: "Boards of Canada"},
			})
			model.SetFocusedRow(test.focusedRow)

			rendered := testutil.StripANSI(model.Render(22, 5))
			assert.Contains(
				t,
				rendered,
				"Autechre",
				"the row window must start at the first row, render output:\n%s",
				rendered,
			)
			assert.Contains(t, rendered, "Boards of Canada", "render output:\n%s", rendered)
		})
	}
}

func TestRenderFocusedRowScrollsWindow(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{
		{Text: "Autechre"},
		{Text: "Aphex Twin"},
		{Text: "Boards of Canada"},
		{Text: "Squarepusher"},
		{Text: "Venetian Snares"},
	})
	model.SetFocusedRow(4)

	// height 5 leaves an inner height of 3, so the window must scroll to the last three rows.
	rendered := testutil.StripANSI(model.Render(22, 5))
	assert.Contains(
		t,
		rendered,
		"Squarepusher",
		"the window must reach the focused last row, render output:\n%s",
		rendered,
	)
	assert.Contains(
		t,
		rendered,
		"Venetian Snares",
		"the window must reach the focused last row, render output:\n%s",
		rendered,
	)
	assert.NotContains(
		t,
		rendered,
		"Autechre",
		"the window must have scrolled past the first row, render output:\n%s",
		rendered,
	)
}

func TestRenderScrollOnlyAtWindowBounds(t *testing.T) {
	t.Parallel()

	// height 6 leaves an inner height of 4, so rows one..four are visible at offset 0.
	model := newScrollingTestModel()

	// the cursor walks inside the visible window, the list must not move.
	model.SetFocusedRow(1)
	rendered := testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"one", "two", "three", "four"}, visibleRows(rendered), "render output:\n%s", rendered)
	model.SetFocusedRow(2)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"one", "two", "three", "four"}, visibleRows(rendered), "render output:\n%s", rendered)
	model.SetFocusedRow(3)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"one", "two", "three", "four"}, visibleRows(rendered), "render output:\n%s", rendered)

	// stepping onto the last row of the rows (out of the window) shifts the window by one.
	model.SetFocusedRow(4)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"two", "three", "four", "five"}, visibleRows(rendered), "render output:\n%s", rendered)

	// stepping back up inside the window keeps the window still.
	model.SetFocusedRow(3)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"two", "three", "four", "five"}, visibleRows(rendered), "render output:\n%s", rendered)
	model.SetFocusedRow(2)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"two", "three", "four", "five"}, visibleRows(rendered), "render output:\n%s", rendered)

	// stepping out of the window's top snaps the window back up.
	model.SetFocusedRow(0)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"one", "two", "three", "four"}, visibleRows(rendered), "render output:\n%s", rendered)

	// a jump from a bottom-edge window without walking inside also snaps straight to the top.
	model = newScrollingTestModel()
	model.SetFocusedRow(4)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"two", "three", "four", "five"}, visibleRows(rendered), "render output:\n%s", rendered)
	model.SetFocusedRow(0)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"one", "two", "three", "four"}, visibleRows(rendered), "render output:\n%s", rendered)
}

func TestRenderScrollStaleOffsetShrinkingRows(t *testing.T) {
	t.Parallel()

	// replacing the rows with a smaller set while the window is scrolled deep must clamp the offset instead of
	// slicing out of range or hiding rows.
	model := newScrollingTestModel()
	model.SetFocusedRow(4)
	rendered := testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"two", "three", "four", "five"}, visibleRows(rendered), "render output:\n%s", rendered)

	model.SetRows([]Row{{Text: "one"}, {Text: "two"}})
	model.SetFocusedRow(1)
	rendered = testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"one", "two"}, visibleRows(rendered), "render output:\n%s", rendered)
}

func TestRenderScrollStaleOffsetGrowingHeight(t *testing.T) {
	t.Parallel()

	// rendering at a height that fits all rows must reset the window to the top.
	model := newScrollingTestModel()
	model.SetFocusedRow(4)
	rendered := testutil.StripANSI(model.Render(22, 6))
	assert.Equal(t, []string{"two", "three", "four", "five"}, visibleRows(rendered), "render output:\n%s", rendered)

	rendered = testutil.StripANSI(model.Render(22, 10))
	assert.Equal(
		t,
		[]string{"one", "two", "three", "four", "five"},
		visibleRows(rendered),
		"render output:\n%s", rendered,
	)
}

// newColumnTestModel seeds a two-column card with a header and a populated percent table.
func newColumnTestModel() *Model {
	model := New()
	model.SetColumnHeaders([]string{"no", "name"})
	model.SetColumnWidths([]int{30, 70})
	model.SetRows([]Row{
		{Columns: []string{"1", "Autechre"}},
		{Columns: []string{"2", "Aphex Twin"}},
	})

	return model
}

func TestRenderColumnHeadersAndCells(t *testing.T) {
	t.Parallel()

	model := newColumnTestModel()

	testutil.AssertSnapshot(t, "render_column", model.Render(24, 6))
}

func TestRenderColumnWidthPercentsNormalizeByTheirSum(t *testing.T) {
	t.Parallel()

	// only the percents' proportions decide the geometry: tables summing to 100 and elsewhere must render identically.
	rows := []Row{{Columns: []string{"1", "Autechre"}}, {Columns: []string{"2", "Aphex Twin"}}}

	summingModel := New()
	summingModel.SetColumnHeaders([]string{"no", "name"})
	summingModel.SetColumnWidths([]int{40, 60})
	summingModel.SetRows(append([]Row(nil), rows...))

	scaledModel := New()
	scaledModel.SetColumnHeaders([]string{"no", "name"})
	scaledModel.SetColumnWidths([]int{20, 30})
	scaledModel.SetRows(append([]Row(nil), rows...))

	for _, width := range []int{16, 24, 37} {
		assert.Equal(
			t,
			testutil.StripANSI(summingModel.Render(width, 6)),
			testutil.StripANSI(scaledModel.Render(width, 6)),
			"width=%d, the render must depend on percent proportions only", width,
		)
	}
}

func TestSetColumnWidthsNonPositivePercentPanics(t *testing.T) {
	t.Parallel()

	// a non-positive percent is a developer error.
	assert.PanicsWithValue(
		t,
		"[card:SetColumnWidths] column width percents must be positive, got 0",
		func() { New().SetColumnWidths([]int{50, 0, 50}) },
	)
	assert.PanicsWithValue(
		t,
		"[card:SetColumnWidths] column width percents must be positive, got -40",
		func() { New().SetColumnWidths([]int{50, -40}) },
	)
}

func TestRenderColumnDegeneratePercentSumRendersWithoutColumns(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetColumnHeaders([]string{"no", "name"})
	model.SetColumnWidths([]int{math.MaxInt64, math.MaxInt64, 2})
	model.SetRows([]Row{{Columns: []string{"1", "Autechre"}}})

	rendered := testutil.StripANSI(model.Render(24, 5))
	assert.NotContains(
		t,
		rendered,
		"Autechre",
		"a degenerate percent sum must render without columns, render output:\n%s",
		rendered,
	)
}

func TestRenderColumnCellsFillInnerWidth(t *testing.T) {
	t.Parallel()

	// the row cells plus the gaps must fill the inner width exactly, at any width.
	model := newColumnTestModel()
	for _, width := range []int{10, 24, 37, 80, 121} {
		rendered := testutil.StripANSI(model.Render(width, 6))
		lines := splitLines(rendered)
		// a filled row keeps the whole card line at exactly the render width, border to border.
		assert.Equal(
			t,
			width,
			ansi.StringWidth(lines[2]),
			"width=%d, the column row must fill the card's line exactly, render output:\n%s", width, rendered,
		)
	}
}

func TestRenderColumnOverlongCellTruncates(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetColumnHeaders([]string{"no", "name"})
	model.SetColumnWidths([]int{30, 70})
	model.SetRows([]Row{{Columns: []string{"1", "Autechre"}}})

	rendered := testutil.StripANSI(model.Render(12, 5))
	lines := splitLines(rendered)
	assert.Contains(
		t,
		lines[2],
		"Aute…",
		"an over-wide cell must truncate with an ellipsis, render output:\n%s",
		rendered,
	)
}

func TestRenderColumnHeaderScrollsStableAboveRows(t *testing.T) {
	t.Parallel()

	// the header line stays above the window while the rows scroll under it.
	model := New()
	model.SetColumnHeaders([]string{"no", "name"})
	model.SetColumnWidths([]int{30, 70})
	model.SetRows([]Row{
		{Columns: []string{"1", "one"}},
		{Columns: []string{"2", "two"}},
		{Columns: []string{"3", "three"}},
		{Columns: []string{"4", "four"}},
		{Columns: []string{"5", "five"}},
	})
	model.SetFocusedRow(4)

	rendered := testutil.StripANSI(model.Render(24, 6))
	lines := splitLines(rendered)
	assert.Contains(
		t,
		lines[1],
		"name",
		"the header must be the card's first content line, render output:\n%s",
		rendered,
	)
	assert.Contains(t, rendered, "five", "the window must reach the focused last row, render output:\n%s", rendered)
	assert.NotContains(
		t,
		rendered,
		"one ",
		"the window must have scrolled past the first row, render output:\n%s",
		rendered,
	)
}

func TestRenderColumnRowMoreCellsThanColumnsDropsTail(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetColumnWidths([]int{100})
	model.SetRows([]Row{{Columns: []string{"kept", "dropped"}}})

	rendered := testutil.StripANSI(model.Render(22, 4))
	assert.Contains(t, rendered, "kept", "render output:\n%s", rendered)
	assert.NotContains(
		t,
		rendered,
		"dropped",
		"cells past the percent table must not render, render output:\n%s",
		rendered,
	)
}

func TestColumnCellWidthsCapsClampAndDistributeOverflow(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetColumnWidths([]int{5, 19, 19, 19, 6, 6, 8, 9, 9})
	model.SetColumnConstraints([]ColumnConstraint{
		{MaxWidth: 0},
		{AbsorbsOverflow: true},
		{AbsorbsOverflow: true},
		{MaxWidth: 0},
		{MaxWidth: 6},
		{MaxWidth: 6},
		{MaxWidth: 9},
		{MaxWidth: 9},
		{MaxWidth: 10},
	})

	assert.Equal(t, []int{14, 88, 89, 53, 6, 6, 9, 9, 10}, model.columnCellWidths(300))
}

func TestColumnCellWidthsBelowCapsKeepsPercentMath(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetColumnWidths([]int{5, 19, 19, 19, 6, 6, 8, 9, 9})
	model.SetColumnConstraints([]ColumnConstraint{
		{MaxWidth: 0},
		{AbsorbsOverflow: true},
		{AbsorbsOverflow: true},
		{MaxWidth: 0},
		{MaxWidth: 6},
		{MaxWidth: 6},
		{MaxWidth: 9},
		{MaxWidth: 9},
		{MaxWidth: 10},
	})

	uncappedModel := New()
	uncappedModel.SetColumnWidths([]int{5, 19, 19, 19, 6, 6, 8, 9, 9})

	// width 80 leaves 64 cells, everything lands under its cap.
	for _, availableWidth := range []int{40, 50, 64, 72} {
		assert.Equal(
			t,
			uncappedModel.columnCellWidths(availableWidth),
			model.columnCellWidths(availableWidth),
			"availableWidth=%d, caps must not engage below their limit", availableWidth,
		)
	}
}

func TestColumnCellWidthsWithoutAbsorbersLeavesFreedWidthUnused(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetColumnWidths([]int{50, 50})
	model.SetColumnConstraints([]ColumnConstraint{{MaxWidth: 4}, {MaxWidth: 4}})

	assert.Equal(t, []int{4, 4}, model.columnCellWidths(60))
}
