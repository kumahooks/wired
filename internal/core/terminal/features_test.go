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

func TestFeaturesTrackKittyGraphics(t *testing.T) {
	t.Parallel()

	var features Features
	features.SetKittyGraphicsSupport()

	assert.True(t, features.SupportsKittyGraphics())
}
