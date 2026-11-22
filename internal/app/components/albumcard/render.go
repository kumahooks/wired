package albumcard

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"wired/internal/app/components/box"
	"wired/internal/core/audio"
)

// displayLine is one rendered line of the album card's content, before the box wraps it.
type displayLine struct {
	text       string // the line's composed content, styled, without the box border.
	logicalRow int    // the row index the line highlights for, -1 when the line is not selectable.
}

// Render draws the album card.
func (model *Model) Render(width int, height int) string {
	innerHeight := max(height-box.BorderHeight, 0)
	lines := model.displayLines(max(width-box.BorderWidth, 0))

	if innerHeight > 0 && len(lines) > 0 {
		// read the resolved scroll, clamped locally so render never mutates the model.
		offset := min(max(model.scroll, 0), max(len(lines)-innerHeight, 0))
		lines = lines[offset:min(offset+innerHeight, len(lines))]
	}

	return model.renderBox(lines, width, height)
}

// renderBox wraps the visible album lines in the focus-styled box, embedding the card's label in the bottom edge and
// padding the content to the box's inner size so the border always closes.
func (model *Model) renderBox(lines []displayLine, width int, height int) string {
	innerWidth := max(width-box.BorderWidth, 0)
	innerHeight := max(height-box.BorderHeight, 0)

	border := model.style.border
	if model.focused {
		border = model.style.borderFocused
	}

	rendered := make([]string, 0, innerHeight)
	for index := range innerHeight {
		content := ""
		if index < len(lines) {
			content = lines[index].text
		}

		rendered = append(rendered, padToWidth(content, innerWidth))
	}

	return box.Render(strings.Join(rendered, "\n"), box.Options{
		Width:       width,
		Height:      height,
		Border:      border,
		BottomTexts: []string{model.bottomLabel},
		Direction:   box.RightToLeft,
	})
}

// displayLines composes the album sections into display lines, walking the sections in the same order buildRows built
// the rows so each line's logicalRow maps back to the navigation cursor.
func (model *Model) displayLines(innerWidth int) []displayLine {
	if len(model.sections) == 0 {
		return nil
	}

	// the cover image column is reserved when it leaves the track list enough room beside it.
	coverReserved := model.coverReserved(innerWidth)
	textWidth := innerWidth
	if coverReserved {
		textWidth = innerWidth - coverColumns - coverGutterWidth
	}

	var lines []displayLine
	logicalRow := 0

	for _, section := range model.sections {
		var coverLines []string
		if coverReserved && !model.coverFogged {
			coverLines = model.coverLines(section)
		}

		if section.Header != "" {
			lines = append(lines, model.renderHeaderLine(section.Header, innerWidth, logicalRow))
			logicalRow++
		}

		lines = append(lines, model.blockLines(coverLines, coverReserved, textWidth, section.Tracks, logicalRow)...)
		logicalRow += len(section.Tracks)
	}

	return lines
}

// coverReserved reports whether the cover image column is reserved at the given inner width.
func (model *Model) coverReserved(innerWidth int) bool {
	return model.coverSupported && innerWidth >= coverColumns+coverGutterWidth+minimumTrackColumnWidth
}

// blockLines composes one album's block, with the track table header, one line per track, with the cover image column on
// the left. When coverLines is nil but the column is reserved, the cover column renders blank.
func (model *Model) blockLines(
	coverLines []string,
	coverReserved bool,
	textWidth int,
	tracks []Track,
	startLogicalRow int,
) []displayLine {
	blockHeight := sectionBlockHeight(len(tracks), coverReserved)
	lines := make([]displayLine, 0, blockHeight)

	for index := range blockHeight {
		prefix := ""
		if coverReserved {
			if index < len(coverLines) {
				prefix = coverLines[index]
			} else {
				prefix = strings.Repeat(" ", coverColumns)
			}

			prefix += strings.Repeat(" ", coverGutterWidth)
		}

		line := displayLine{logicalRow: -1}
		switch {
		case index == 0:
			line = model.renderColumnHeaderLine(textWidth)
		case index <= len(tracks):
			line = model.renderTrackLine(tracks[index-1], index-1, textWidth, startLogicalRow+index-1)
		}
		line.text = prefix + line.text

		lines = append(lines, line)
	}

	return lines
}

// renderHeaderLine renders an album's name row, highlighted when the cursor is on it.
func (model *Model) renderHeaderLine(name string, width int, logicalRow int) displayLine {
	text := truncateAndPad(name, width)

	style := model.style.albumHeader
	if model.focused && model.cursor == logicalRow {
		style = model.style.trackFocused
	}

	return displayLine{text: style.Render(text), logicalRow: logicalRow}
}

// renderTrackLine renders a track's index, title, and length row within the track column, highlighted when the cursor is
// on it.
func (model *Model) renderTrackLine(track Track, position int, width int, logicalRow int) displayLine {
	text := trackCellsLine(strconv.Itoa(position), track.Title, audio.FormatTrackLength(track.Length), width)

	style := model.style.trackNormal
	if model.focused && model.cursor == logicalRow {
		style = model.style.trackFocused
	}

	return displayLine{text: style.Render(text), logicalRow: logicalRow}
}

// renderColumnHeaderLine renders the track table's column header row.
func (model *Model) renderColumnHeaderLine(width int) displayLine {
	text := trackCellsLine(indexColumnHeader, titleColumnHeader, lengthColumnHeader, width)
	return displayLine{text: model.style.columnHeader.Render(text), logicalRow: -1}
}

// sectionBlockHeight returns one album section's display line height.
func sectionBlockHeight(trackCount int, coverReserved bool) int {
	height := 1 + trackCount // header line + trackCount
	if coverReserved {
		height = max(height, coverRows)
	}

	return height
}

// trackCellsLine composes a track table line from its index, title, and length cells.
func trackCellsLine(indexText string, title string, lengthText string, width int) string {
	if width < minimumTrackColumnWidth {
		return truncateAndPad(title, width)
	}

	titleWidth := width - indexColumnWidth - lengthColumnWidth - columnGapWidth*2
	gap := strings.Repeat(" ", columnGapWidth)

	return truncateAndPad(indexText, indexColumnWidth) +
		gap +
		truncateAndPad(title, titleWidth) +
		gap +
		truncateAndPad(lengthText, lengthColumnWidth)
}

// coverImageLineBlock returns an album's cover placeholder cells, one string per cover row.
func coverImageLineBlock(imageID int) []string {
	return strings.Split(coverImagePlaceholderCells(imageID), "\n")
}

// truncateAndPad truncates a text to a cell width and pads the remainder with spaces.
func truncateAndPad(text string, width int) string {
	if ansi.StringWidth(text) > width {
		text = ansi.Truncate(text, max(width-1, 0), "…")
	}

	return padToWidth(text, width)
}

// padToWidth right-pads a rendered line to the given display width.
func padToWidth(text string, width int) string {
	if padding := width - ansi.StringWidth(text); padding > 0 {
		return text + strings.Repeat(" ", padding)
	}

	return text
}
