// Package albumcard renders a bordered box listing the albums of a selected artist, or the tracks of the selected album.
package albumcard

import (
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/components/box"
	"wired/internal/core/theme"
)

// New returns an empty album card seeded with the default theme.
func New() *Model {
	return &Model{
		cursor: -1,
		style:  newStyle(theme.Default()),
	}
}

// SetSections swaps the album blocks the card renders and resolves the cursor against the new rows. A cursor whose row
// key still exists keeps its position, otherwise the cursor deselects.
func (model *Model) SetSections(sections []Section) {
	model.sections = make([]Section, len(sections))
	for sectionIndex, section := range sections {
		copied := section
		copied.Tracks = append([]Track(nil), section.Tracks...)
		model.sections[sectionIndex] = copied
	}

	model.rows = model.buildRows()
	model.cursor = resolveCursorByKey(model.cursorKey, model.rows)
	model.cursorKey = rowKeyAt(model.rows, model.cursor)
	model.recomputeScroll()
}

// SetViewport records the card's total render size the scroll resolves against and recomputes the scroll offset.
func (model *Model) SetViewport(width int, height int) {
	model.viewportWidth = width
	model.viewportHeight = height
	model.recomputeScroll()
}

// recomputeScroll resolves the scroll offset against the stored viewport, so render only reads it.
func (model *Model) recomputeScroll() {
	innerHeight := max(model.viewportHeight-box.BorderHeight, 0)
	if innerHeight <= 0 {
		model.scroll = 0
		return
	}

	innerWidth := max(model.viewportWidth-box.BorderWidth, 0)
	lineCount, cursorLine := model.layout(innerWidth)
	model.scroll = model.resolveScroll(lineCount, cursorLine, innerHeight)
}

// buildRows derives the selectable rows from the sections, in the same order the display lines render.
func (model *Model) buildRows() []row {
	var rows []row
	for _, section := range model.sections {
		if section.Header != "" {
			rows = append(rows, row{
				key:      section.AlbumKey,
				albumKey: section.AlbumKey,
				isHeader: true,
			})
		}

		for _, track := range section.Tracks {
			rows = append(rows, row{
				key:      track.Path,
				albumKey: section.AlbumKey,
			})
		}
	}

	return rows
}

// SetBottomLabel stores the text embedded in the bottom border.
func (model *Model) SetBottomLabel(label string) {
	model.bottomLabel = label
}

// SetFocused stores whether the card is the focused card on screen.
func (model *Model) SetFocused(focused bool) {
	model.focused = focused
}

// Selected returns the album or track under the cursor.
func (model *Model) Selected() (Selection, bool) {
	if model.cursor < 0 || model.cursor >= len(model.rows) {
		return Selection{}, false
	}

	current := model.rows[model.cursor]
	if current.isHeader {
		return Selection{IsAlbum: true, AlbumKey: current.albumKey}, true
	}

	return Selection{IsAlbum: false, AlbumKey: current.albumKey, TrackPath: current.key}, true
}

// Cursor returns the focused row index within the card, -1 for no selection.
func (model *Model) Cursor() int {
	return model.cursor
}

// RowCount returns the number of selectable rows the card holds.
func (model *Model) RowCount() int {
	return len(model.rows)
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

// ApplyCoverImageSupport records the terminal's placeholder support and cell pixel size, and returns the command that
// transmits the cover bitmap when the terminal supports it. A terminal without placeholder support or without a known
// cell size disables the cover column.
func (model *Model) ApplyCoverImageSupport(supported bool, cellPixelWidth int, cellPixelHeight int) tea.Cmd {
	coverSupported := supported && cellPixelWidth > 0 && cellPixelHeight > 0
	if model.coverSupported != coverSupported {
		model.coverSupported = coverSupported
		model.recomputeScroll()
	}
	if !coverSupported {
		return nil
	}

	key := coverImageTransmitKey{
		imageID:         coverImageID(),
		cellPixelWidth:  cellPixelWidth,
		cellPixelHeight: cellPixelHeight,
	}
	if key == model.coverTransmitKey {
		return nil
	}
	model.coverTransmitKey = key

	return func() tea.Msg {
		message, ok := coverTransmitMessage(cellPixelWidth, cellPixelHeight)
		if !ok {
			return nil
		}

		return message
	}
}

// InvalidateCoverTransmit drops the transmitted cover record, so the next ApplyCoverImageSupport transmits it again.
func (model *Model) InvalidateCoverTransmit() {
	model.coverTransmitKey = coverImageTransmitKey{}
}

// SetFogged records whether a view overlay is fogging the base. While fogged the cover column keeps its width and height
// but renders blank.
func (model *Model) SetFogged(fogged bool) {
	model.coverFogged = fogged
}

// resolveCursorByKey resolves a cursor that must land on the row carrying cursorKey. An empty cursorKey deselects.
func resolveCursorByKey(cursorKey string, rows []row) int {
	if cursorKey == "" {
		return -1
	}

	for index, current := range rows {
		if current.key == cursorKey {
			return index
		}
	}

	return -1
}

// rowKeyAt returns the key of the row at the given index, or "" when the index holds no row.
func rowKeyAt(rows []row, index int) string {
	if index < 0 || index >= len(rows) {
		return ""
	}

	return rows[index].key
}
