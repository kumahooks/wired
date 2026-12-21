// Package terminal tracks the running terminal's rendering features.
package terminal

// The largest values a terminal reply may carry, in pixels and cells. Reports outside these ranges are ignored.
const (
	maxCellPixelWidth         = 64
	maxCellPixelHeight        = 128
	maxTerminalPixelDimension = 16384
	maxTerminalCellDimension  = 4096
)

// Features tracks what the terminal can render, gathered from the feature probes QuerySequence asks for.
type Features struct {
	kittyGraphics bool // whether the terminal answered the Kitty graphics query successfully.
	columns       int  // the terminal width in cells.
	rows          int  // the terminal height in cells.
	pixelWidth    int  // the terminal width in pixels.
	pixelHeight   int  // the terminal height in pixels.
	cellWidth     int  // the terminal cell width in pixels.
	cellHeight    int  // the terminal cell height in pixels.
}

// SetKittyGraphicsSupport records that the terminal answered the Kitty graphics query successfully.
func (features *Features) SetKittyGraphicsSupport() {
	features.kittyGraphics = true
}

// SetPixelSize records the terminal's text-area pixel size.
func (features *Features) SetPixelSize(width int, height int) {
	if !withinRange(width, maxTerminalPixelDimension) || !withinRange(height, maxTerminalPixelDimension) {
		return
	}

	features.pixelWidth = width
	features.pixelHeight = height
}

// SetCellSize records the terminal's cell size in pixels.
func (features *Features) SetCellSize(width int, height int) {
	if !withinRange(width, maxCellPixelWidth) || !withinRange(height, maxCellPixelHeight) {
		return
	}

	features.cellWidth = width
	features.cellHeight = height
}

// SetCellDimensions records the terminal's size in cells.
func (features *Features) SetCellDimensions(columns int, rows int) {
	if !withinRange(columns, maxTerminalCellDimension) || !withinRange(rows, maxTerminalCellDimension) {
		return
	}

	// terminal size changed so this value is stale. reset until the resize message fixes the size.
	if features.columns > 0 && features.rows > 0 && (features.columns != columns || features.rows != rows) {
		features.pixelWidth = 0
		features.pixelHeight = 0
	}

	features.columns = columns
	features.rows = rows
}

// SupportsKittyGraphics reports whether the terminal answered the Kitty graphics query successfully.
func (features Features) SupportsKittyGraphics() bool {
	return features.kittyGraphics
}

// CellPixelSize returns the terminal cell size in pixels.
func (features Features) CellPixelSize() (int, int) {
	if features.cellWidth > 0 && features.cellHeight > 0 {
		return features.cellWidth, features.cellHeight
	}

	if features.columns == 0 || features.rows == 0 {
		return 0, 0
	}

	cellWidth := features.pixelWidth / features.columns
	cellHeight := features.pixelHeight / features.rows
	if !withinRange(cellWidth, maxCellPixelWidth) || !withinRange(cellHeight, maxCellPixelHeight) {
		return 0, 0
	}

	return cellWidth, cellHeight
}

// withinRange reports whether a terminal dimension is positive and no larger than its limit.
func withinRange(value int, limit int) bool {
	return value > 0 && value <= limit
}
