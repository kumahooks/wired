// Package albumcard renders a bordered box listing the albums of a selected artist, or the tracks of the selected album.
package albumcard

import (
	"wired/internal/app/components/box"
	"wired/internal/core/theme"
)

// New returns an empty album card seeded with the default theme.
func New() *Model {
	return &Model{
		cursor:      -1,
		style:       newStyle(theme.Default()),
		coverImages: make(map[string]int),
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

// SetCoverSupport records whether the terminal supports the kitty cover protocol and reports whether it changed.
func (model *Model) SetCoverSupport(supported bool) bool {
	if model.coverSupported == supported {
		return false
	}

	model.coverSupported = supported
	model.recomputeScroll()

	return true
}

// SetCoverImage records the kitty image id an album renders.
func (model *Model) SetCoverImage(albumKey string, imageID int) {
	if imageID <= 0 {
		return
	}

	if model.coverImages == nil {
		model.coverImages = make(map[string]int)
	}
	model.coverImages[albumKey] = imageID
}

// ClearCoverImage drops one album's rendered bitmap record.
func (model *Model) ClearCoverImage(albumKey string) {
	delete(model.coverImages, albumKey)
}

// ResetCoverImages drops every rendered bitmap record.
func (model *Model) ResetCoverImages() {
	clear(model.coverImages)
}

// VisibleAlbumKeys returns the album keys whose sections intersect the rendered viewport.
func (model *Model) VisibleAlbumKeys() []string {
	visibleAlbumKeys := make([]string, 0, len(model.sections))
	model.walkVisibleSections(func(section Section) bool {
		if section.AlbumKey != "" {
			visibleAlbumKeys = append(visibleAlbumKeys, section.AlbumKey)
		}

		return true
	})

	return visibleAlbumKeys
}

// IsAlbumVisible reports whether an album's section intersects the rendered viewport.
func (model *Model) IsAlbumVisible(albumKey string) bool {
	isVisible := false
	model.walkVisibleSections(func(section Section) bool {
		if section.AlbumKey == albumKey {
			isVisible = true
			return false
		}

		return true
	})

	return isVisible
}

// walkVisibleSections calls yield for each section intersecting the rendered viewport, in render order.
func (model *Model) walkVisibleSections(yield func(Section) bool) {
	if len(model.sections) == 0 {
		return
	}

	innerWidth := max(model.viewportWidth-box.BorderWidth, 0)
	coverReserved := model.coverReserved(innerWidth)
	if !coverReserved {
		return
	}

	innerHeight := max(model.viewportHeight-box.BorderHeight, 0)
	if innerHeight <= 0 {
		return
	}

	startLine := 0

	for _, section := range model.sections {
		blockHeight := sectionBlockHeight(len(section.Tracks), coverReserved)
		if section.Header != "" {
			blockHeight++
		}
		endLine := startLine + blockHeight

		if endLine > model.scroll && startLine < model.scroll+innerHeight {
			if !yield(section) {
				return
			}
		}

		startLine = endLine
	}
}

// SetFogged records whether a view overlay is fogging the base. While fogged the cover column keeps its width and height
// but renders blank.
func (model *Model) SetFogged(fogged bool) {
	model.coverFogged = fogged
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

// coverLines returns an album's cover cells once its bitmap was transmitted.
func (model *Model) coverLines(section Section) []string {
	imageID, isTransmitted := model.coverImages[section.AlbumKey]
	if !isTransmitted {
		return nil
	}

	return coverImageLineBlock(imageID)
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
