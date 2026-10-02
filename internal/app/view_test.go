package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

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
	assert.Contains(t, footerLine, "100%", "footer line missing the volume item:\n%s", rendered)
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
	assert.Contains(t, footerLine, "100%", "footer line missing the volume item:\n%s", rendered)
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
