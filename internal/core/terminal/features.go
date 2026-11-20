// Package terminal tracks the running terminal's rendering features.
package terminal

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
	features.pixelWidth = width
	features.pixelHeight = height
}

// SetCellSize records the terminal's cell size in pixels.
func (features *Features) SetCellSize(width int, height int) {
	features.cellWidth = width
	features.cellHeight = height
}

// SetCellDimensions records the terminal's size in cells.
func (features *Features) SetCellDimensions(columns int, rows int) {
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

	return features.pixelWidth / features.columns, features.pixelHeight / features.rows
}
