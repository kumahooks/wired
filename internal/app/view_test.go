package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/audio"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/testutil"
)

func TestViewContentTerminalTooSmallWidth(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.windowWidth = 10

	assert.Equal(t, "the window is too small", model.viewContent())
}

func TestViewContentTerminalTooSmallHeight(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.windowHeight = 10

	assert.Equal(t, "the window is too small", model.viewContent())
}

func TestViewContentTerminalTooSmallBoth(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.windowWidth = 10
	model.windowHeight = 10

	assert.Equal(t, "the window is too small", model.viewContent())
}

func TestViewContentBootstrappingRendersNothing(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	assert.Equal(t, uiBootstrapping, model.state)
	assert.Empty(t, model.viewContent())
}

func TestViewContentInitializing(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiInitializing)
	assert.Equal(t, uiInitializing, model.state)

	rendered := model.viewContent()
	assert.True(
		t,
		strings.Contains(testutil.StripANSI(rendered), "wire(d) is starting..."),
		"viewContent() missing card header substring:\n%s",
		rendered,
	)
}

func TestViewContentUnknownState(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.state = uiState(99)

	assert.Empty(t, model.viewContent())
}

func TestViewContentLibraryRendersFooter(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiLibrary)

	rendered := testutil.StripANSI(model.viewContent())
	lines := strings.Split(strings.TrimRight(rendered, "\n"), "\n")

	footerLine := lines[len(lines)-1]
	assert.Len(t, []rune(footerLine), model.windowWidth, "footer line is not full width:\n%s", rendered)
	assert.True(t, strings.HasPrefix(footerLine, "   Idle "), "footer line missing the mode item:\n%s", rendered)
	assert.Contains(t, footerLine, "50%", "footer line missing the volume item:\n%s", rendered)
	assert.True(
		t,
		strings.HasSuffix(footerLine, " wire_d   "),
		"footer line missing the app name item:\n%s",
		rendered,
	)
}

func TestViewContentPlaylistRendersFooter(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiPlaylist)

	rendered := testutil.StripANSI(model.viewContent())
	lines := strings.Split(strings.TrimRight(rendered, "\n"), "\n")

	footerLine := lines[len(lines)-1]
	assert.Len(t, []rune(footerLine), model.windowWidth, "footer line is not full width:\n%s", rendered)
	assert.Contains(t, footerLine, "50%", "footer line missing the volume item:\n%s", rendered)
	assert.True(
		t,
		strings.HasSuffix(footerLine, " wire_d   "),
		"footer line missing the app name item:\n%s",
		rendered,
	)
}

func TestViewContentLogsRendersFooter(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiLogs)

	rendered := testutil.StripANSI(model.viewContent())
	lines := strings.Split(strings.TrimRight(rendered, "\n"), "\n")

	footerLine := lines[len(lines)-1]
	assert.Len(t, []rune(footerLine), model.windowWidth, "footer line is not full width:\n%s", rendered)
	assert.Contains(t, footerLine, "50%", "footer line missing the volume item:\n%s", rendered)
	assert.True(
		t,
		strings.HasSuffix(footerLine, " wire_d   "),
		"footer line missing the app name item:\n%s",
		rendered,
	)
}

func TestViewContentInitializingHasNoFooter(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiInitializing)

	rendered := testutil.StripANSI(model.viewContent())

	assert.NotContains(t, rendered, "wire_d ", "initializing view should not render the footer:\n%s", rendered)
}

func TestViewContentOverlayFogsBase(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)

	// An open overlay fogs the base.
	withoutOverlay := model.viewContent()
	assert.NotContains(t, withoutOverlay, "\x1b[2m", "plain view must not be fogged")

	model.openOverlay = overlayLibraryStats
	withOverlay := model.viewContent()

	assert.Contains(t, withOverlay, "\x1b[2m", "an open overlay must faint the base view")
	assert.NotEqual(t, withoutOverlay, withOverlay, "an open overlay must recede the base view's colors")
	assert.Contains(t, withOverlay, "library stats", "the overlay card must render on top")
}

func TestViewContentOverlayComposition(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	updatedModel, _ := model.Update(tea.WindowSizeMsg{Width: 79, Height: 40})
	model = updatedModel.(*UIModel)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiLibrary)
	model.openOverlay = overlayLibraryStats

	testutil.AssertSnapshot(t, "view_composition_library_stats_overlay", model.viewContent())
}

func TestViewContentLastfmOverlayComposition(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	updatedModel, _ := model.Update(tea.WindowSizeMsg{Width: 79, Height: 40})
	model = updatedModel.(*UIModel)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiLibrary)
	model.lastfmModel.Open()
	model.openOverlay = overlayLastfm

	testutil.AssertSnapshot(t, "view_composition_lastfm_overlay", model.viewContent())
}

func TestViewContentMetatagsOverlayComposition(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	updatedModel, _ := model.Update(tea.WindowSizeMsg{Width: 79, Height: 40})
	model = updatedModel.(*UIModel)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiLibrary)
	model.metatagsModel.Open(
		"/music/aphex twin/selected ambient works 85-92/01 xtal.flac",
		audio.Metatags{
			"ALBUM":  {"Selected Ambient Works 85-92"},
			"ARTIST": {"Aphex Twin"},
			"TITLE":  {"Xtal"},
		},
	)
	model.openOverlay = overlayMetatags

	testutil.AssertSnapshot(t, "view_composition_metatags_overlay", model.viewContent())
}

func TestViewContentMusicBrainzOverlayComposition(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	updatedModel, _ := model.Update(tea.WindowSizeMsg{Width: 79, Height: 40})
	model = updatedModel.(*UIModel)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiLibrary)

	trackPath := "/music/aphex twin/selected ambient works 85-92/01 xtal.flac"
	metatags := audio.Metatags{
		"TITLE":  {"Xtal"},
		"ALBUM":  {"Old Album"},
		"ARTIST": {"Aphex Twin"},
	}
	model.metatagsModel.Open(trackPath, metatags)
	model.musicBrainzModel.Open(trackPath, metatags, musicbrainzapi.NewLookupProgress(3))
	model.musicBrainzModel.OpenReview(musicbrainzapi.TrackMetadata{
		Title:       "Xtal",
		Album:       "Selected Ambient Works 85-92",
		Artist:      "Aphex Twin",
		AlbumArtist: "Aphex Twin",
		TrackNumber: "1",
		TrackTotal:  "13",
		Date:        "1992-02-12",
		Label:       "Apollo",
		Genres:      []string{"ambient"},
	})
	model.openOverlay = overlayMusicBrainz

	testutil.AssertSnapshot(t, "view_composition_musicbrainz_overlay", model.viewContent())
}

func TestViewContentOnboardingOverlayComposition(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	updatedModel, _ := model.Update(tea.WindowSizeMsg{Width: 79, Height: 40})
	model = updatedModel.(*UIModel)
	model.footerModel.SetAppName(model.config.Title)
	model.setState(uiLibrary)
	model.openOverlay = overlayOnboarding

	testutil.AssertSnapshot(t, "view_composition_onboarding_overlay", model.viewContent())
}

func TestView(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.config.Title = "test-title"

	view := model.View()

	assert.True(t, view.AltScreen, "view.AltScreen = false, want true")
	assert.Equal(t, tea.MouseModeNone, view.MouseMode)
	assert.Equal(t, "test-title", view.WindowTitle)
	assert.Equal(t, model.viewContent(), view.Content)
}
