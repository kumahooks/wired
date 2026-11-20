package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
)

// seedLibraryCoverContent switches to the library and gives it one browsable file.
func seedLibraryCoverContent(model *UIModel) {
	model.setState(uiLibrary)
	model.library.File["/music/artist a/album x/01.flac"] = &audio.AudioFile{
		Path:   "/music/artist a/album x/01.flac",
		Title:  "track",
		Artist: "artist a",
		Album:  "album x",
	}
	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))
}

func TestReconcileCoverSupportGatesOnGraphicsAndCellSize(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	// without a kitty answer nothing is transmitted.
	model.terminalFeatures.SetCellDimensions(80, 24)
	model.terminalFeatures.SetPixelSize(800, 480)
	assert.Nil(t, model.reconcileCoverSupport())

	// once graphics support is answered and the cell size is known, the library still needs content.
	model.terminalFeatures.SetKittyGraphicsSupport()
	assert.Nil(t, model.reconcileCoverSupport(), "a hidden library must not transmit a cover")

	model.setState(uiLibrary)
	assert.Nil(t, model.reconcileCoverSupport(), "an empty library must not transmit a cover")

	seedLibraryCoverContent(model)
	command := model.reconcileCoverSupport()
	require.NotNil(t, command)

	// an unchanged cell size transmits nothing more.
	assert.Nil(t, model.reconcileCoverSupport(), "an unchanged cover must not transmit again")

	// invalidating the transmitted bitmap, as a screen clear does, retransmits it.
	model.libraryModel.InvalidateCoverTransmit()
	assert.NotNil(t, model.reconcileCoverSupport())
}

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

func TestWindowResizeInvalidatesCoverTransmit(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedLibraryCoverContent(model)
	model.terminalFeatures.SetCellDimensions(80, 24)
	model.terminalFeatures.SetPixelSize(800, 480)
	model.terminalFeatures.SetKittyGraphicsSupport()

	require.NotNil(t, model.reconcileCoverSupport())
	require.Nil(t, model.reconcileCoverSupport())

	_, command := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	message := executeCmd(t, command)

	transmitted := false
	if batch, isBatch := message.(tea.BatchMsg); isBatch {
		for _, batchCommand := range []tea.Cmd(batch) {
			if _, ok := executeCmd(t, batchCommand).(tea.RawMsg); ok {
				transmitted = true
			}
		}
	} else {
		_, transmitted = message.(tea.RawMsg)
	}

	assert.True(t, transmitted, "the resize must retransmit the cleared cover")
}
