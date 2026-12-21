package terminal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFeaturesDeriveCellSizeFromPixels(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetCellDimensions(80, 24)
	features.SetPixelSize(800, 480)

	cellWidth, cellHeight := features.CellPixelSize()
	assert.Equal(t, 10, cellWidth)
	assert.Equal(t, 20, cellHeight)
}

func TestFeaturesPreferReportedCellSize(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetPixelSize(800, 480)
	features.SetCellSize(7, 15)

	cellWidth, cellHeight := features.CellPixelSize()
	assert.Equal(t, 7, cellWidth)
	assert.Equal(t, 15, cellHeight)
}

func TestFeaturesDropPixelSizeWhenCellDimensionsChange(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetCellDimensions(120, 40)
	features.SetPixelSize(1200, 800)
	features.SetCellDimensions(180, 40)

	cellWidth, cellHeight := features.CellPixelSize()
	assert.Zero(t, cellWidth)
	assert.Zero(t, cellHeight)
}

func TestFeaturesAcceptPixelSizeBeforeCellDimensions(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetPixelSize(800, 480)
	features.SetCellDimensions(80, 24)

	cellWidth, cellHeight := features.CellPixelSize()
	assert.Equal(t, 10, cellWidth)
	assert.Equal(t, 20, cellHeight)
}

func TestFeaturesKeepReportedCellSizeAcrossCellDimensionChanges(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetCellSize(10, 20)
	features.SetCellDimensions(120, 40)
	features.SetCellDimensions(180, 40)

	cellWidth, cellHeight := features.CellPixelSize()
	assert.Equal(t, 10, cellWidth)
	assert.Equal(t, 20, cellHeight)
}

func TestFeaturesTrackKittyGraphics(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetKittyGraphicsSupport()

	assert.True(t, features.SupportsKittyGraphics())
}

func TestFeaturesRejectOutOfRangeCellSize(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetCellSize(maxCellPixelWidth+1, maxCellPixelHeight+1)
	features.SetPixelSize(maxTerminalPixelDimension+1, maxTerminalPixelDimension+1)
	features.SetCellDimensions(maxTerminalCellDimension+1, maxTerminalCellDimension+1)

	cellWidth, cellHeight := features.CellPixelSize()
	assert.Zero(t, cellWidth)
	assert.Zero(t, cellHeight)
}

func TestFeaturesKeepValidValuesWhenAReplacementIsRejected(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetCellSize(10, 20)
	features.SetCellSize(maxCellPixelWidth+1, 20)

	cellWidth, cellHeight := features.CellPixelSize()
	assert.Equal(t, 10, cellWidth)
	assert.Equal(t, 20, cellHeight)
}
