package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/testutil"
)

// seedCoverTerminal advertises kitty support, a cell pixel size, and a window wide enough to reserve the cover column.
func seedCoverTerminal(model *UIModel) {
	model.handleWindowResize(tea.WindowSizeMsg{Width: 120, Height: 40})
	model.terminalFeatures.SetCellDimensions(120, 40)
	model.terminalFeatures.SetPixelSize(1200, 800)
	model.terminalFeatures.SetKittyGraphicsSupport()
}

// seedLibraryTrack switches to the library and gives it one browsable file.
func seedVisibleLibraryTrack(model *UIModel, trackPath string) {
	model.setState(uiLibrary)
	model.library.File[trackPath] = &audio.AudioFile{
		Path:   trackPath,
		Title:  "track",
		Artist: "lain",
		Album:  "wired",
	}
	model.adoptCatalog(audio.BuildCatalog(model.library))
}

// seedLibraryCoverContent seeds the library with one track beside a cover file, and returns the track path.
func seedLibraryCoverContent(t *testing.T, model *UIModel) string {
	t.Helper()

	directory := t.TempDir()
	writeTestCoverPNG(t, directory)

	trackPath := filepath.Join(directory, "01.flac")
	seedVisibleLibraryTrack(model, trackPath)

	return trackPath
}

// writeTestCoverPNG writes a small decodable cover file into the directory.
func writeTestCoverPNG(t *testing.T, directory string) {
	t.Helper()

	picture := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := range 2 {
		for x := range 2 {
			picture.Set(x, y, color.White)
		}
	}

	var buffer bytes.Buffer
	require.NoError(t, png.Encode(&buffer, picture))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "cover.png"), buffer.Bytes(), 0o644))
}

// loadTestCover drives the cover lookup through the root model and returns the produced load and transmission messages.
func loadTestCover(t *testing.T, model *UIModel) (coverLoadedMessage, coverTransmittedMessage) {
	t.Helper()

	loaded, isLoaded := findMessage[coverLoadedMessage](executeBatchTree(t, model.reconcileCovers()))
	require.True(t, isLoaded, "reconcileCovers did not produce a coverLoadedMessage")

	_, transmitCommand := model.Update(loaded)
	transmitted, isTransmitted := findMessage[coverTransmittedMessage](executeBatchTree(t, transmitCommand))
	require.True(t, isTransmitted, "handleCoverLoadedMessage did not produce a coverTransmittedMessage")

	return loaded, transmitted
}

// applyTestCover loads an album cover and applies the transmitted bitmap without replaying the raw write.
func applyTestCover(t *testing.T, model *UIModel) {
	t.Helper()

	_, transmitted := loadTestCover(t, model)
	model.Update(coverAppliedMessage{
		albumKey:        transmitted.albumKey,
		generation:      transmitted.generation,
		imageID:         transmitted.imageID,
		cellPixelWidth:  transmitted.cellPixelWidth,
		cellPixelHeight: transmitted.cellPixelHeight,
	})
}

// executeBatchTree runs a command and flattens every nested batch message into the messages its commands produce.
func executeBatchTree(t *testing.T, command tea.Cmd) []tea.Msg {
	t.Helper()

	if command == nil {
		return nil
	}

	return flattenBatchMessage(t, executeCmd(t, command))
}

// flattenBatchMessage expands a batch message into the messages its commands produce.
func flattenBatchMessage(t *testing.T, message tea.Msg) []tea.Msg {
	t.Helper()

	batch, isBatch := message.(tea.BatchMsg)
	if !isBatch {
		return []tea.Msg{message}
	}

	messages := make([]tea.Msg, 0, len(batch))
	for _, command := range []tea.Cmd(batch) {
		messages = append(messages, executeBatchTree(t, command)...)
	}

	return messages
}

// findMessage returns the first message of type T.
func findMessage[T any](messages []tea.Msg) (T, bool) {
	var zero T
	for _, message := range messages {
		if typed, ok := message.(T); ok {
			return typed, true
		}
	}

	return zero, false
}

func TestReconcileCoversGatesOnGraphicsSupport(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.handleWindowResize(tea.WindowSizeMsg{Width: 120, Height: 40})
	seedLibraryCoverContent(t, model)

	assert.Nil(t, model.reconcileCovers(), "without kitty support nothing is resolved")

	model.terminalFeatures.SetCellDimensions(120, 40)
	model.terminalFeatures.SetKittyGraphicsSupport()
	model.terminalFeatures.SetPixelSize(1200, 800)
	require.NotNil(t, model.reconcileCovers())
}

func TestReconcileCoversGatesOnVisibleLibrary(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	model.setState(uiPlaylist)

	assert.Nil(t, model.reconcileCovers(), "a hidden library does not resolve covers")

	model.setState(uiLibrary)
	assert.Nil(t, model.reconcileCovers(), "an empty library does not resolve covers")
}

func TestAppliedCoverRendersPlaceholderCells(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)

	loaded, transmitted := loadTestCover(t, model)
	require.NotNil(t, loaded.image)
	require.NoError(t, transmitted.err)
	require.NotEmpty(t, transmitted.raw)

	rendered := testutil.StripANSI(model.libraryModel.Render(model.windowWidth, model.contentHeight()))
	assert.NotContains(t, rendered, string(kitty.Placeholder), "the cells wait for the bitmap to be applied")

	model.Update(coverAppliedMessage{
		albumKey:        transmitted.albumKey,
		generation:      transmitted.generation,
		imageID:         transmitted.imageID,
		cellPixelWidth:  transmitted.cellPixelWidth,
		cellPixelHeight: transmitted.cellPixelHeight,
	})

	rendered = testutil.StripANSI(model.libraryModel.Render(model.windowWidth, model.contentHeight()))
	assert.Contains(t, rendered, string(kitty.Placeholder), "the cells render once the bitmap is applied")
}

func TestStaleCoverTransmissionDoesNotWrite(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)

	_, transmitted := loadTestCover(t, model)
	model.invalidateCoverTransmissions()

	_, command := model.Update(transmitted)
	messages := executeBatchTree(t, command)

	for _, message := range messages {
		raw, isRaw := message.(tea.RawMsg)
		if isRaw {
			assert.NotContains(t, raw.Msg, "a=T", "a stale transmission must not write a bitmap")
		}
	}

	_, isTransmitted := findMessage[coverTransmittedMessage](messages)
	assert.True(t, isTransmitted, "the current generation retransmits from the cached cover")
}

func TestCoverTransmissionAfterLeavingLibraryDoesNotWrite(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)

	_, transmitted := loadTestCover(t, model)
	model.setState(uiPlaylist)

	_, command := model.Update(transmitted)
	for _, message := range executeBatchTree(t, command) {
		raw, isRaw := message.(tea.RawMsg)
		if isRaw {
			assert.NotContains(t, raw.Msg, "a=T", "a hidden library must not write a cover bitmap")
		}
	}
}

func TestResizeRetransmitsTheCachedCoverWithoutLoading(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)
	applyTestCover(t, model)

	// a resize asks for fresh terminal dimensions before fitting again.
	_, resizeCommand := model.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	executeBatchTree(t, resizeCommand)
	_, sizeCommand := model.Update(uv.PixelSizeEvent{Width: 1000, Height: 800})
	messages := executeBatchTree(t, sizeCommand)

	_, isLoaded := findMessage[coverLoadedMessage](messages)
	assert.False(t, isLoaded, "a resize reuses the cached cover")
	_, isTransmitted := findMessage[coverTransmittedMessage](messages)
	assert.True(t, isTransmitted, "a resize retransmits the cached cover")
}

func TestResizeDoesNotFitCoversToStalePixelSize(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)
	applyTestCover(t, model)

	_, resizeCommand := model.Update(tea.WindowSizeMsg{Width: 180, Height: 40})
	resizeMessages := executeBatchTree(t, resizeCommand)

	_, isTransmitted := findMessage[coverTransmittedMessage](resizeMessages)
	assert.False(t, isTransmitted, "a resize must not fit the cover to stale pixel dimensions")

	_, sizeCommand := model.Update(uv.PixelSizeEvent{Width: 1800, Height: 800})
	transmitted, isTransmitted := findMessage[coverTransmittedMessage](executeBatchTree(t, sizeCommand))
	require.True(t, isTransmitted, "the fresh pixel size retransmits the cached cover")
	assert.Equal(t, 10, transmitted.cellPixelWidth)
	assert.Equal(t, 20, transmitted.cellPixelHeight)
}

func TestCoverLoadResultForChangedPathsIsDropped(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	trackPath := seedLibraryCoverContent(t, model)

	loaded, isLoaded := findMessage[coverLoadedMessage](executeBatchTree(t, model.reconcileCovers()))
	require.True(t, isLoaded)

	newPath := filepath.Join(filepath.Dir(trackPath), "02.flac")
	model.library.File = map[string]*audio.AudioFile{
		newPath: {Path: newPath, Artist: "lain", Album: "wired", Title: "two"},
	}
	model.adoptCatalog(audio.BuildCatalog(model.library))

	_, command := model.Update(loaded)
	reloaded, isReloaded := findMessage[coverLoadedMessage](executeBatchTree(t, command))
	require.True(t, isReloaded, "the changed album is requested again")
	assert.Equal(t, []string{newPath}, reloaded.trackPaths)
}

func TestCoverLookupWithoutReadableTracksTransmitsThePlaceholder(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)

	// the directory holds no audio file and no cover file, so the lookup settles without art.
	seedVisibleLibraryTrack(model, filepath.Join(t.TempDir(), "01.flac"))

	loaded, isLoaded := findMessage[coverLoadedMessage](executeBatchTree(t, model.reconcileCovers()))
	require.True(t, isLoaded)

	_, transmitCommand := model.Update(loaded)
	transmitted, isTransmitted := findMessage[coverTransmittedMessage](executeBatchTree(t, transmitCommand))
	require.True(t, isTransmitted)
	require.NoError(t, transmitted.err)
	assert.NotEmpty(t, transmitted.raw, "a resolved album without art renders the placeholder")
}

func TestCoverLookupReadErrorTransmitsThePlaceholder(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)

	blockerPath := filepath.Join(t.TempDir(), "blocker")
	require.NoError(t, os.WriteFile(blockerPath, []byte("not a directory"), 0o644))
	seedVisibleLibraryTrack(model, filepath.Join(blockerPath, "track.flac"))

	loaded, isLoaded := findMessage[coverLoadedMessage](executeBatchTree(t, model.reconcileCovers()))
	require.True(t, isLoaded)
	require.Error(t, loaded.err)

	_, transmitCommand := model.Update(loaded)
	transmitted, isTransmitted := findMessage[coverTransmittedMessage](executeBatchTree(t, transmitCommand))
	require.True(t, isTransmitted)
	require.NoError(t, transmitted.err)
	assert.NotEmpty(t, transmitted.raw)
}

func TestLibrarySelectionChangedActionReconcilesCovers(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)

	loaded, isLoaded := findMessage[coverLoadedMessage](
		executeBatchTree(t, model.handleComponentAction(action.LibrarySelectionChangedAction{})),
	)
	assert.True(t, isLoaded)
	assert.NotEmpty(t, loaded.albumKey)
}

func TestReconcileCoversGatesOnUnknownCellSize(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.handleWindowResize(tea.WindowSizeMsg{Width: 120, Height: 40})
	seedLibraryCoverContent(t, model)
	model.terminalFeatures.SetKittyGraphicsSupport()

	assert.Nil(t, model.reconcileCovers(), "an unknown cell pixel size disables covers")
}

func TestAdoptingCatalogResetsCovers(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)
	applyTestCover(t, model)

	model.adoptCatalog(audio.BuildCatalog(model.library))
	loaded, isLoaded := findMessage[coverLoadedMessage](executeBatchTree(t, model.reconcileCovers()))
	assert.True(t, isLoaded, "a catalog adoption re-reads the visible cover")
	assert.NotEmpty(t, loaded.albumKey)
}
