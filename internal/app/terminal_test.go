package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/stretchr/testify/assert"
)

func TestFoldTerminalFeaturesTracksGraphicsResponses(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	assert.True(t, foldTerminalFeatures(&model.terminalFeatures, uv.KittyGraphicsEvent{Payload: []byte("EINVAL")}))
	assert.False(t, model.terminalFeatures.SupportsKittyGraphics(), "an error reply must not enable graphics")

	assert.True(t, foldTerminalFeatures(&model.terminalFeatures, uv.KittyGraphicsEvent{Payload: []byte("OK")}))
	assert.True(t, model.terminalFeatures.SupportsKittyGraphics())
}

func TestFoldTerminalFeaturesReportsCoverRelevantMessages(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	assert.True(t, foldTerminalFeatures(&model.terminalFeatures, uv.KittyGraphicsEvent{Payload: []byte("OK")}))
	assert.True(t, foldTerminalFeatures(&model.terminalFeatures, uv.PixelSizeEvent{Width: 800, Height: 480}))
	assert.True(t, foldTerminalFeatures(&model.terminalFeatures, uv.CellSizeEvent{Width: 10, Height: 20}))
	assert.True(t, foldTerminalFeatures(&model.terminalFeatures, tea.WindowSizeMsg{Width: 80, Height: 24}))
	assert.False(t, foldTerminalFeatures(&model.terminalFeatures, tea.KeyPressMsg{}))
}
