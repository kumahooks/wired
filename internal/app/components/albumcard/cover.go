package albumcard

import (
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

// CoverCellSize returns the cover image's fixed width and height in terminal cells.
func CoverCellSize() (columns int, rows int) {
	return coverColumns, coverRows
}

// coverImagePlaceholderCells builds the fixed coverRows x coverColumns grid of Kitty placeholder runes for an image id.
// Each row carries its row diacritic, and the foreground color encodes the image id so the terminal maps the cells onto
// the transmitted bitmap.
func coverImagePlaceholderCells(imageID int) string {
	placeholderColor := coverPlaceholderColor(imageID)
	colorSequence := ansi.NewStyle().ForegroundColor(placeholderColor).String()
	extraDiacritic := imageID >> 24 & 0xff

	var builder strings.Builder
	for row := range coverRows {
		// the color and the row/column diacritics are written once per row, the terminal fills the columns.
		builder.WriteString(colorSequence)
		builder.WriteRune(kitty.Placeholder)
		builder.WriteRune(kitty.Diacritic(row))
		builder.WriteRune(kitty.Diacritic(0))
		if extraDiacritic > 0 {
			builder.WriteRune(kitty.Diacritic(extraDiacritic))
		}

		for range coverColumns - 1 {
			builder.WriteString(colorSequence)
			builder.WriteRune(kitty.Placeholder)
		}

		if row < coverRows-1 {
			builder.WriteByte('\n')
		}
	}

	return builder.String()
}

// coverPlaceholderColor derives the placeholder cell color that encodes the image id.
func coverPlaceholderColor(imageID int) color.Color {
	if imageID <= 0xff {
		return ansi.IndexedColor(uint8(imageID))
	}

	return color.RGBA{
		R: uint8(imageID >> 16 & 0xff),
		G: uint8(imageID >> 8 & 0xff),
		B: uint8(imageID & 0xff),
		A: 0xff,
	}
}
