package metatags

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
	"wired/internal/core/testutil"
)

// testTrackPath is the file path the render tests open the card for.
const testTrackPath = "/music/test track.flac"

// newTestModel returns a metatags model with the default keymap.
func newTestModel(t *testing.T) *Model {
	t.Helper()

	return New(testutil.DefaultKeyMap(t))
}

// sampleMetatags returns a representative tag set for the render tests.
func sampleMetatags() audio.Metatags {
	return audio.Metatags{
		"TITLE":       {"Xtal"},
		"ALBUM":       {"Selected Ambient Works 85-92"},
		"ARTIST":      {"Aphex Twin"},
		"ALBUMARTIST": {"Aphex Twin"},
		"ARTISTS":     {"Aphex Twin", "Richard D. James"},
		"TRACKNUMBER": {"1"},
		"TRACKTOTAL":  {"13"},
		"DATE":        {"1992-02-12"},
		"LABEL":       {"Apollo"},
		"GENRE":       {"ambient", "techno"},
		"DISCNUMBER":  {"1"},
		"COMMENT":     {"a comment that must not render"},
	}
}

// findLineContaining returns the first rendered line holding the given text.
func findLineContaining(t *testing.T, lines []string, text string) string {
	t.Helper()

	for _, line := range lines {
		if strings.Contains(line, text) {
			return line
		}
	}

	require.FailNowf(t, "line not found", "no rendered line contains %q", text)

	return ""
}

// contentPadding returns how many cells surround the text inside a bordered card line.
func contentPadding(line string, text string) (left int, right int) {
	content := strings.TrimPrefix(line, "│")
	content = strings.TrimSuffix(content, "│")

	index := strings.Index(content, text)
	if index < 0 {
		return 0, 0
	}

	return lipgloss.Width(content[:index]), lipgloss.Width(content[index+len(text):])
}

// abs returns the absolute value of the given integer.
func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}

func TestRenderShowsMetatags(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	testutil.AssertSnapshot(t, "render_metatags", model.Render(80, 40))
}

func TestRenderHeaderAndSubtitleShareACenteredLine(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	rendered := testutil.StripANSI(model.Render(80, 40))
	lines := strings.Split(rendered, "\n")

	headerLine := findLineContaining(t, lines, headerTitle)
	require.Contains(t, headerLine, headerSubtitle, "the subtitle must sit on the header line:\n%s", headerLine)
	require.Contains(t, headerLine, headerSeparator, "the subtitle must be separated from the title:\n%s", headerLine)

	headerText := headerTitle + headerSeparator + headerSubtitle
	left, right := contentPadding(headerLine, headerText)
	assert.LessOrEqual(t, abs(left-right), 1, "the header must be centered:\n%s", headerLine)
}

func TestRenderShowsBothCards(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	rendered := testutil.StripANSI(model.Render(80, 40))

	assert.Contains(t, rendered, trackCardTitle, "render output:\n%s", rendered)
	assert.Contains(t, rendered, releaseCardTitle, "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "Disc", "disc fields must not render:\n%s", rendered)
	assert.NotContains(t, rendered, "Comment", "comment must not render:\n%s", rendered)

	for _, label := range []string{"title", "album", "artist", "album artist", "artists"} {
		assert.Contains(t, rendered, label, "render output:\n%s", rendered)
	}
	for _, label := range []string{"track number", "track total", "date", "label", "genre"} {
		assert.Contains(t, rendered, label, "render output:\n%s", rendered)
	}
}

func TestRenderJoinsMultipleValues(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	rendered := testutil.StripANSI(model.Render(80, 40))

	assert.Contains(t, rendered, "Aphex Twin; Richard D. James", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "ambient; techno", "render output:\n%s", rendered)
}

func TestRenderShowsSeparateTrackNumberAndTotal(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	rendered := testutil.StripANSI(model.Render(80, 40))
	lines := strings.Split(rendered, "\n")

	assert.NotContains(t, rendered, "1/13", "the track position must not be rendered as a single value:\n%s", rendered)
	assert.Contains(
		t,
		findLineContaining(t, lines, metatagfields.TrackNumberLabel),
		"1",
		"render output:\n%s",
		rendered,
	)
	assert.Contains(
		t,
		findLineContaining(t, lines, metatagfields.TrackTotalLabel),
		"13",
		"render output:\n%s",
		rendered,
	)
}

func TestRenderMissingValuesShowPlaceholder(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, nil)

	testutil.AssertSnapshot(t, "render_empty", model.Render(80, 40))

	rendered := testutil.StripANSI(model.Render(80, 40))
	expectedPlaceholders := len(model.trackRows) + len(model.releaseRows)
	assert.Equal(
		t,
		expectedPlaceholders,
		strings.Count(rendered, emptyValueText),
		"every missing tag must render the placeholder:\n%s",
		rendered,
	)
}

func TestRenderSanitizesValues(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{
		"TITLE": {"\x1b[31mred\x1b[0m\x00\nnext"},
	})

	require.NotEmpty(t, model.trackRows)
	assert.Contains(t, model.trackRows[0].Value, "red next", "newlines must fold into spaces")
	assert.NotContains(t, model.trackRows[0].Value, "\x1b", "ANSI sequences must be stripped")
	assert.NotContains(t, model.trackRows[0].Value, "\x00", "control characters must be folded into spaces")
}

func TestRenderStaysContentSized(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	shortWindow := model.Render(80, 40)
	tallWindow := model.Render(80, 60)

	assert.Equal(t, lipgloss.Height(shortWindow), lipgloss.Height(tallWindow), "the card must not grow with the window")
	assert.Less(t, lipgloss.Height(shortWindow), 40, "the card must stay content sized")
}

func TestRenderValuesAreRightAligned(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	rendered := testutil.StripANSI(model.Render(80, 40))
	lines := strings.Split(rendered, "\n")

	titleLine := findLineContaining(t, lines, "Xtal")
	labelLine := findLineContaining(t, lines, "Apollo")

	assert.True(
		t,
		strings.HasSuffix(titleLine, "Xtal│ │"),
		"values must sit against the card's right border:\n%s",
		titleLine,
	)
	assert.True(
		t,
		strings.HasSuffix(labelLine, "Apollo│ │"),
		"values must sit against the card's right border:\n%s",
		labelLine,
	)
}

func TestRenderButtonsAreLeftAligned(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	rendered := testutil.StripANSI(model.Render(80, 40))
	lines := strings.Split(rendered, "\n")
	buttonsLine := findLineContaining(t, lines, editButtonLabel)

	assert.Less(
		t,
		strings.Index(buttonsLine, editButtonLabel),
		labelColumnWidth,
		"buttons must sit at the left:\n%s",
		buttonsLine,
	)
}

func TestRenderExpandsWidthForLongValues(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	longValue := strings.Repeat("a", 60)
	model.Open(testTrackPath, audio.Metatags{"TITLE": {longValue}})

	rendered := testutil.StripANSI(model.Render(120, 40))

	assert.Contains(t, rendered, longValue, "the full value must render:\n%s", rendered)
	assert.NotContains(t, rendered, "...", "the value must not truncate:\n%s", rendered)
	assert.Equal(t, 60+borderWidth+labelColumnWidth+fieldValueLeftPadding+frameOverhead, lipgloss.Width(rendered))
}

func TestRenderTruncatesLongValuesAtMaxWidth(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{
		"GENRE": {
			"Alternative Rock",
			"Indie Rock",
			"J-Rock",
			"Rock",
			"Shoegaze",
			"Dream Pop",
			"Asian Rock",
		},
	})

	testutil.AssertSnapshot(t, "render_truncated_value", model.Render(120, 40))

	rendered := model.Render(120, 40)
	stripped := testutil.StripANSI(rendered)

	assert.Equal(t, maxMetatagsCardWidth+frameOverhead, lipgloss.Width(rendered))
	assert.Contains(t, stripped, "...", "the overflowing value must truncate:\n%s", stripped)
	assert.NotContains(t, stripped, "Asian Rock", "the trailing overflow must not render:\n%s", stripped)
}

func TestRenderTinyWindowShowsSizeMessage(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	testutil.AssertSnapshot(t, "render_tiny_window", model.Render(36, 6))

	rendered := testutil.StripANSI(model.Render(36, 6))
	assert.Contains(t, rendered, "the window is too small", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, trackCardTitle, "render output:\n%s", rendered)
}

func TestRenderFitsWindow(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	for _, windowSize := range []struct {
		width  int
		height int
	}{
		{80, 40},
		{80, 24},
		{80, 22},
		{80, 21},
		{metatagsCardWidth + frameOverhead - 1, 40},
		{metatagsCardWidth + frameOverhead, 40},
		{120, 40},
		{36, 6},
	} {
		rendered := model.Render(windowSize.width, windowSize.height)

		assert.True(
			t,
			lipgloss.Height(rendered) <= windowSize.height && lipgloss.Width(rendered) <= windowSize.width,
			"render at %dx%d overflows the window:\n%s",
			windowSize.width,
			windowSize.height,
			testutil.StripANSI(rendered),
		)

		lines := strings.Split(testutil.StripANSI(rendered), "\n")
		lastLine := lines[len(lines)-1]
		assert.True(
			t,
			strings.HasPrefix(lastLine, "╰") && strings.HasSuffix(lastLine, "╯"),
			"render at %dx%d clipped the card's bottom border:\n%s",
			windowSize.width,
			windowSize.height,
			testutil.StripANSI(rendered),
		)
	}

	tooNarrow := testutil.StripANSI(model.Render(metatagsCardWidth+frameOverhead-1, 40))
	assert.Contains(t, tooNarrow, smallWindowText, "one column short must show the small-window message")

	exactWidth := testutil.StripANSI(model.Render(metatagsCardWidth+frameOverhead, 40))
	assert.Contains(t, exactWidth, trackCardTitle, "the fixed width must render at the exact boundary")
}
