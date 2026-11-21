package library

import (
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/components/albumcard"
	"wired/internal/core/audio"
	"wired/internal/core/testutil"
)

func TestRenderEmptyLibrary(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	testutil.AssertSnapshot(t, "render_empty_library", model.Render(80, 24))
}

func TestRenderArtistModePopulated(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	testutil.AssertSnapshot(t, "render_artist_mode_populated", model.Render(80, 24))
}

func TestRenderAlbumModePopulated(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.changeCardMode()

	testutil.AssertSnapshot(t, "render_album_mode_populated", model.Render(80, 24))
}

func TestRenderArtistModeShowsAllAlbumsExpanded(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)

	testutil.AssertSnapshot(t, "render_artist_mode_all_albums_expanded", model.Render(80, 24))
}

func TestMinWindowWidthFitsBothCardsAtMinimumWidth(t *testing.T) {
	t.Parallel()

	availableWidth := minWindowWidth - screenPaddingWidth*2
	mainWidth := availableWidth * mainCardWidthPercent / 100
	secondWidth := availableWidth - mainWidth

	assert.GreaterOrEqual(t, mainWidth, minimumMainCardWidth)
	assert.GreaterOrEqual(t, secondWidth, albumcard.MinimumWidth)
}

func TestRenderTinyWindowShowsMessage(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	rendered := testutil.StripANSI(model.Render(20, 6))
	// the message word-wraps on a tiny window, so assert on a fragment.
	assert.Contains(t, rendered, "small to render", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "Artist", "render output:\n%s", rendered)

	testutil.AssertSnapshot(t, "render_tiny_window", model.Render(20, 6))
}

func TestRenderHeaderAndLabels(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	artistMode := testutil.StripANSI(model.Render(80, 24))
	assert.Contains(t, artistMode, "library", "render output:\n%s", artistMode)
	assert.Contains(t, artistMode, "are you feel good?", "render output:\n%s", artistMode)
	assert.Contains(t, artistMode, "artist", "render output:\n%s", artistMode)
	assert.Contains(t, artistMode, "albums", "render output:\n%s", artistMode)
	assert.Contains(t, artistMode, "tracks", "render output:\n%s", artistMode)
	assert.Contains(t, artistMode, "Artist", "render output:\n%s", artistMode)
	assert.Contains(t, artistMode, "Albums", "render output:\n%s", artistMode)

	model.changeCardMode()

	albumMode := testutil.StripANSI(model.Render(80, 24))
	assert.Contains(t, albumMode, "album", "render output:\n%s", albumMode)
	assert.Contains(t, albumMode, "tracks", "render output:\n%s", albumMode)
	assert.Contains(t, albumMode, "Album", "render output:\n%s", albumMode)
	assert.Contains(t, albumMode, "Files", "render output:\n%s", albumMode)
	assert.NotContains(t, albumMode, "albums", "render output:\n%s", albumMode)
}

func TestRenderFitsWindow(t *testing.T) {
	t.Parallel()

	for _, windowSize := range []struct {
		width  int
		height int
	}{
		{minWindowWidth - 1, minWindowHeight},
		{minWindowWidth, minWindowHeight},
		{80, 24},
		{120, 40},
	} {
		model := newPopulatedTestModel(t)

		rendered := model.Render(windowSize.width, windowSize.height)
		assert.True(
			t,
			lipgloss.Height(rendered) <= windowSize.height && lipgloss.Width(rendered) <= windowSize.width,
			"render at %dx%d overflows the window:\n%s",
			windowSize.width,
			windowSize.height,
			testutil.StripANSI(rendered),
		)
	}
}

func TestRenderBoundaryDimensionsSwitchLayout(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// at exactly minWindowWidth the cards render, one column narrower the small-window message shows.
	atMinimum := testutil.StripANSI(model.Render(minWindowWidth, 24))
	assert.Contains(t, atMinimum, "arti", "render output:\n%s", atMinimum)
	assert.NotContains(t, atMinimum, "the window is too", "render output:\n%s", atMinimum)

	belowMinimum := testutil.StripANSI(model.Render(minWindowWidth-1, 24))
	assert.Contains(t, belowMinimum, "small to render", "render output:\n%s", belowMinimum)
	assert.NotContains(t, belowMinimum, "arti", "render output:\n%s", belowMinimum)

	// the same switch on the height boundary.
	atMinHeight := testutil.StripANSI(model.Render(80, minWindowHeight))
	assert.Contains(t, atMinHeight, "artist a", "render output:\n%s", atMinHeight)

	belowMinHeight := testutil.StripANSI(model.Render(80, minWindowHeight-1))
	assert.Contains(t, belowMinHeight, "small to render", "render output:\n%s", belowMinHeight)
	assert.NotContains(t, belowMinHeight, "artist a", "render output:\n%s", belowMinHeight)
}

func TestRenderHighlightedCursorOnFocusedCard(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	rendered := testutil.StripANSI(model.Render(80, 24))

	// the cursor's selected row is rendered, and the second card has no selection yet, so there's no highlight there.
	assert.Contains(t, rendered, "artist a", "render output:\n%s", rendered)

	// the unfocused album card still renders its album rows, always expanded.
	assert.Contains(t, rendered, "album x", "render output:\n%s", rendered)
}

func TestRenderAlbumsAlwaysShowTrackTitles(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)

	rendered := testutil.StripANSI(model.Render(80, 24))
	assert.Contains(t, rendered, "album x", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "album y", "render output:\n%s", rendered)
	// every album's tracks render inline, without an expand step.
	assert.Contains(t, rendered, "artist a album x", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "artist a album y", "render output:\n%s", rendered)
}

func TestRenderLongNamesDoNotOverflowCards(t *testing.T) {
	t.Parallel()

	library := audio.NewLibrary()
	longName := strings.Repeat("anextremelylongdirectoryname", 8)
	path := "/music/" + longName + "/01 track.flac"
	library.File[path] = &audio.AudioFile{
		Path:   path,
		Title:  strings.Repeat("alongtitle", 20),
		Artist: longName,
		Album:  longName,
	}

	model := newTestModel(t)
	model.SetCatalog(audio.BuildCatalog(library))

	rendered := testutil.StripANSI(model.Render(80, 24))
	lines := strings.Split(rendered, "\n")

	for _, line := range lines {
		if !strings.Contains(line, "│") {
			continue
		}

		assert.True(
			t,
			strings.HasSuffix(strings.TrimRight(line, " "), "│"),
			"card row overflowed its card: %q", line,
		)
	}
}

func TestRenderCJKNamesDoNotWrapAndStayValidUTF8(t *testing.T) {
	t.Parallel()

	library := audio.NewLibrary()
	paths := []string{
		"/music/天気予報/01 track one.flac",
		"/music/天気予報/02 track two.flac",
		"/music/air/01 track three.flac",
	}
	for index, path := range paths {
		artist := "天気予報"
		if index == 2 {
			artist = "air"
		}

		library.File[path] = &audio.AudioFile{
			Path:   path,
			Title:  path,
			Artist: artist,
			Album:  "album",
		}
	}

	model := newTestModel(t)
	model.SetCatalog(audio.BuildCatalog(library))

	rendered := model.Render(80, 24)
	assert.True(t, utf8.ValidString(rendered), "render output contains invalid UTF-8")

	stripped := testutil.StripANSI(rendered)
	assert.Contains(t, stripped, "天気予報", "render output:\n%s", stripped)
}

func TestRenderAfterSetCatalogNil(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)

	model.SetCatalog(nil)

	rendered := testutil.StripANSI(model.Render(80, 24))
	assert.Contains(t, rendered, "library", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "artist a", "render output:\n%s", rendered)
}

func TestRenderSmallWindowFallbackFits(t *testing.T) {
	t.Parallel()

	for _, windowSize := range []struct {
		width  int
		height int
	}{
		{1, 1},
		{10, 10},
		{minWindowWidth - 1, 24},
		{80, minWindowHeight - 1},
	} {
		model := newPopulatedTestModel(t)

		rendered := model.Render(windowSize.width, windowSize.height)
		assert.True(
			t,
			lipgloss.Height(rendered) <= windowSize.height && lipgloss.Width(rendered) <= windowSize.width,
			"render at %dx%d overflows the window:\n%s",
			windowSize.width,
			windowSize.height,
			testutil.StripANSI(rendered),
		)
	}
}

func TestRenderApplyThemeChangesOutput(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	before := model.Render(80, 24)

	model.ApplyTheme(testutil.CustomTheme())
	after := model.Render(80, 24)

	assert.NotEqual(t, before, after, "the theme change must be visible in the rendered output")
}

func TestHandleMessageNavigationKeysDriveRender(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	before := testutil.StripANSI(model.Render(80, 24))

	// moving the main card's cursor changes the selected artist and rebuilt second card.
	model.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"})
	after := testutil.StripANSI(model.Render(80, 24))

	require.NotEqual(t, before, after, "the cursor move must change the rendered output")
	assert.Contains(t, after, "artist b", "render output:\n%s", after)
}
