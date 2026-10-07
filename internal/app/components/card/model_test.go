package card

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

// splitLines splits a stripped render output into its lines.
func splitLines(rendered string) []string {
	return strings.Split(rendered, "\n")
}

func TestSetRowsTakeEffect(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "Autechre"}})

	rendered := testutil.StripANSI(model.Render(22, 5))
	assert.Contains(t, rendered, "Autechre", "render output:\n%s", rendered)
}

func TestSetRowsReplacePrevious(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "Autechre"}})
	model.SetRows([]Row{{Text: "Aphex Twin"}})

	rendered := testutil.StripANSI(model.Render(22, 5))
	assert.Contains(t, rendered, "Aphex Twin", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "Autechre", "old rows must be fully replaced, render output:\n%s", rendered)
}

func TestSetRowsEmptyReplacesPrevious(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "Autechre"}})
	model.SetRows(nil)

	rendered := testutil.StripANSI(model.Render(22, 5))
	assert.NotContains(t, rendered, "Autechre", "render output:\n%s", rendered)
}

func TestSetRowsNilSliceRendersLikeEmpty(t *testing.T) {
	t.Parallel()

	emptyModel := New()
	nilModel := New()
	nilModel.SetRows(nil)

	assert.Equal(t,
		testutil.StripANSI(emptyModel.Render(22, 5)),
		testutil.StripANSI(nilModel.Render(22, 5)),
		"a nil row slice must render exactly like no rows")
}

func TestSetRowsCallerSliceMutationIsNotVisible(t *testing.T) {
	t.Parallel()

	model := New()
	rows := []Row{{Text: "Autechre"}, {Text: "Aphex Twin"}}
	model.SetRows(rows)

	// the model owns its render state, mutating the caller's slice afterwards must not leak in.
	rows[0].Text = "MUTATED"

	rendered := testutil.StripANSI(model.Render(22, 5))
	assert.NotContains(t, rendered, "MUTATED", "the model must copy rows at the boundary, render output:\n%s", rendered)
}

func TestSetRowsCallerCellSliceMutationIsNotVisible(t *testing.T) {
	t.Parallel()

	model := New()
	rows := []Row{{Columns: []string{"one", "two"}}}
	model.SetRows(rows)

	// the model owns its render state, mutating the caller's cell slice afterwards must not leak in.
	rows[0].Columns[0] = "MUTATED"

	rendered := testutil.StripANSI(model.Render(24, 5))
	assert.NotContains(
		t,
		rendered,
		"MUTATED",
		"the model must copy column cells at the boundary, render output:\n%s",
		rendered,
	)
}

func TestSetBottomTextsCallerSliceMutationIsNotVisible(t *testing.T) {
	t.Parallel()

	model := New()
	texts := []string{"aaa"}
	model.SetBottomTexts(texts, LeftToRight)

	texts[0] = "MUTATED"

	rendered := testutil.StripANSI(model.Render(22, 5))
	assert.NotContains(
		t,
		rendered,
		"MUTATED",
		"the model must copy bottom texts at the boundary, render output:\n%s",
		rendered,
	)
}

func TestSetBottomTextsNilRendersLikeEmpty(t *testing.T) {
	t.Parallel()

	emptyModel := New()
	nilModel := New()
	nilModel.SetBottomTexts(nil, LeftToRight)

	assert.Equal(t,
		testutil.StripANSI(emptyModel.Render(22, 5)),
		testutil.StripANSI(nilModel.Render(22, 5)),
		"a nil bottom texts slice must render exactly like no texts")
}

func TestSetFocusedTogglesBothWays(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "Autechre"}})

	unfocusedRender := model.Render(22, 5)

	model.SetFocused(true)
	focusedRender := model.Render(22, 5)

	// focus changes only the border color, so the stripped output is identical, the raw ANSI must differ.
	assert.NotEqual(t, unfocusedRender, focusedRender, "focus must change the rendered border style")

	model.SetFocused(false)
	assert.Equal(t, unfocusedRender, model.Render(22, 5), "unfocusing must restore the original render")
}

func TestApplyThemeChangesRenderColors(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{Text: "Autechre"}})
	defaultRender := model.Render(22, 5)

	model.ApplyTheme(testutil.CustomTheme())
	customRender := model.Render(22, 5)

	assert.NotEqual(t, defaultRender, customRender, "a different theme must change the rendered escape sequences")
	assert.Contains(t, customRender, "\x1b[", "the themed render must contain ANSI escape sequences")
}

func TestApplyThemeUsesRequestedColor(t *testing.T) {
	t.Parallel()

	model := New()
	model.ApplyTheme(testutil.CustomTheme())
	model.SetRows([]Row{{Text: "Autechre"}})

	// CustomTheme sets BorderPanel to #1a1a1a, so the unfocused card border must render with that exact color.
	rendered := model.Render(22, 5)
	assert.Contains(
		t,
		rendered,
		"\x1b[38;2;26;26;26m",
		"the unfocused border must use the custom theme's BorderPanel color",
	)
}

func TestRowStyleSelection(t *testing.T) {
	t.Parallel()

	style := newStyle(testutil.DefaultTheme())

	assert.Equal(
		t,
		style.rowNormal,
		style.row(rowStateNormal, nil),
		"rowStateNormal must use the normal row style",
	)
	assert.Equal(
		t,
		style.rowFocused,
		style.row(rowStateFocused, nil),
		"rowStateFocused must use the focused row style",
	)

	customStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000"))
	assert.Equal(
		t,
		customStyle,
		style.row(rowStateNormal, &customStyle),
		"a visual style must replace the normal style",
	)
	assert.Equal(
		t,
		style.rowFocused,
		style.row(rowStateFocused, &customStyle),
		"the cursor's highlight must win over a visual style",
	)
}

func TestRowZeroValueRendersAsOrdinaryLine(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{{}})

	rendered := testutil.StripANSI(model.Render(22, 5))
	lines := splitLines(rendered)
	assert.Contains(t, lines[1], "│", "a zero-value row must render as an ordinary line, render output:\n%s", rendered)
}

func TestRenderRowsKeepRenderOrder(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetRows([]Row{
		{Text: "first"},
		{Text: "second"},
		{Text: "third"},
	})

	rendered := testutil.StripANSI(model.Render(22, 6))
	firstIndex := strings.Index(rendered, "first")
	secondIndex := strings.Index(rendered, "second")
	thirdIndex := strings.Index(rendered, "third")
	assert.Less(t, firstIndex, secondIndex)
	assert.Less(t, secondIndex, thirdIndex)
}

func TestRenderBottomTextsKeepRenderOrder(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetBottomTexts([]string{"one", "two", "three"}, LeftToRight)

	rendered := testutil.StripANSI(model.Render(40, 4))
	firstIndex := strings.Index(rendered, "one")
	secondIndex := strings.Index(rendered, "two")
	thirdIndex := strings.Index(rendered, "three")
	assert.Less(t, firstIndex, secondIndex)
	assert.Less(t, secondIndex, thirdIndex)
}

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

	// "album" (5) + edges (2) + min left (1) + min right (1) = 9: the inclusive fit boundary.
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

	// the text carries its own escape codes, the width math must count display columns, not bytes or runes.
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

func TestSetColumnHeadersCallerSliceMutationIsNotVisible(t *testing.T) {
	t.Parallel()

	model := New()
	headers := []string{"aaa", "bbb"}
	model.SetColumnHeaders(headers)
	model.SetRows([]Row{{Columns: []string{"1", "2"}}})

	headers[0] = "MUTATED"

	rendered := testutil.StripANSI(model.Render(22, 5))
	assert.NotContains(
		t,
		rendered,
		"MUTATED",
		"the model must copy column headers at the boundary, render output:\n%s",
		rendered,
	)
}

func TestSetColumnWidthsCallerSliceMutationIsNotVisible(t *testing.T) {
	t.Parallel()

	model := New()
	percents := []int{50, 50}
	model.SetColumnWidths(percents)
	model.SetColumnHeaders([]string{"aaa", "bbb"})
	model.SetRows([]Row{{Columns: []string{"1", "2"}}})

	renderedBeforeMutation := testutil.StripANSI(model.Render(22, 5))

	percents[0] = 90

	assert.Equal(
		t,
		renderedBeforeMutation,
		testutil.StripANSI(model.Render(22, 5)),
		"the model must copy the percent table at the boundary",
	)
}

func TestSetColumnNilHeadersRenderLikePlainRow(t *testing.T) {
	t.Parallel()

	headerlessModel := New()
	headerlessModel.SetColumnHeaders([]string{"aaa"})
	headerlessModel.SetColumnWidths([]int{100})
	headerlessModel.SetRows([]Row{{Columns: []string{"abc"}}})
	headerlessModel.SetColumnHeaders(nil)

	rendered := testutil.StripANSI(headerlessModel.Render(22, 5))
	lines := splitLines(rendered)
	assert.NotContains(
		t,
		rendered,
		"aaa",
		"a nil header slice must render no header line, render output:\n%s",
		rendered,
	)
	assert.Contains(t, lines[1], "abc", "render output:\n%s", rendered)
}

func TestSetColumnConstraintsCallerSliceMutationIsNotVisible(t *testing.T) {
	t.Parallel()

	model := New()
	constraints := []ColumnConstraint{{MaxWidth: 6, AbsorbsOverflow: true}, {MaxWidth: 9}}
	model.SetColumnConstraints(constraints)
	model.SetColumnWidths([]int{50, 50})
	model.SetRows([]Row{{Columns: []string{"1", "2"}}})

	renderedBeforeMutation := testutil.StripANSI(model.Render(60, 5))

	constraints[0] = ColumnConstraint{}

	assert.Equal(
		t,
		renderedBeforeMutation,
		testutil.StripANSI(model.Render(60, 5)),
		"the model must copy the constraint table at the boundary",
	)
}

func TestSetColumnConstraintsNegativeMaxWidthPanics(t *testing.T) {
	t.Parallel()

	assert.PanicsWithValue(
		t,
		"[card:SetColumnConstraints] column max width must be non-negative, got -1",
		func() { New().SetColumnConstraints([]ColumnConstraint{{MaxWidth: 4}, {MaxWidth: -1}}) },
	)
}

func TestSetRowsVisualStyleCallerMutationIsNotVisible(t *testing.T) {
	t.Parallel()

	model := New()
	visualStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000"))
	model.SetRows([]Row{
		{Text: "plain"},
		{Text: "styled", VisualStyle: &visualStyle},
	})

	renderedBeforeMutation := testutil.StripANSI(model.Render(22, 5))

	visualStyle = visualStyle.Foreground(lipgloss.Color("#00ff00"))

	assert.Equal(
		t,
		renderedBeforeMutation,
		testutil.StripANSI(model.Render(22, 5)),
		"the model must copy a row's visual style at the boundary",
	)
}
