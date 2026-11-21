package albumcard

// MoveCursor shifts the cursor within the rows, wrapping at the edges. A cursor without a selection starts one, so moving
// down selects the first row, and moving up selects the last.
func (model *Model) MoveCursor(delta int) {
	rowCount := len(model.rows)
	if rowCount == 0 {
		return
	}

	if model.cursor < 0 {
		if delta > 0 {
			model.cursor = 0
		} else {
			model.cursor = rowCount - 1
		}
	} else {
		model.cursor = (model.cursor + delta + rowCount) % rowCount
	}

	model.cursorKey = rowKeyAt(model.rows, model.cursor)
	model.recomputeScroll()
}

// SeedSelection lands the cursor on the first row when it holds no selection.
func (model *Model) SeedSelection() {
	if model.cursor < 0 && len(model.rows) > 0 {
		model.cursor = 0
		model.cursorKey = rowKeyAt(model.rows, 0)
	}

	model.recomputeScroll()
}

// ClearSelection drops the cursor, used when the card's content changes entirely.
func (model *Model) ClearSelection() {
	model.cursor = -1
	model.cursorKey = ""
	model.recomputeScroll()
}

// layout returns the display line count and the cursor's display line, without composing text. The cursor line is -1
// when the card holds no selection or the cursor points past the rows.
func (model *Model) layout(innerWidth int) (lineCount int, cursorLine int) {
	cursorLine = -1
	coverReserved := model.coverReserved(innerWidth)

	logicalRow := 0
	for _, section := range model.sections {
		if section.Header != "" {
			if model.cursor == logicalRow {
				cursorLine = lineCount
			}

			lineCount++
			logicalRow++
		}

		if model.cursor >= logicalRow && model.cursor < logicalRow+len(section.Tracks) {
			cursorLine = lineCount + (model.cursor - logicalRow)
			// the track table's header line sits above its first track row.
			cursorLine += 1
		}

		lineCount += sectionBlockHeight(len(section.Tracks), coverReserved)
		logicalRow += len(section.Tracks)
	}

	return lineCount, cursorLine
}

// resolveScroll returns the scroll offset that keeps the cursor's display line within the album list window.
func (model *Model) resolveScroll(lineCount int, cursorLine int, innerHeight int) int {
	scrollLimit := max(lineCount-innerHeight, 0)
	if cursorLine < 0 {
		return min(max(model.scroll, 0), scrollLimit)
	}

	offset := model.scroll
	if cursorLine < offset {
		offset = cursorLine
	} else if cursorLine >= offset+innerHeight {
		offset = cursorLine - innerHeight + 1
	}

	return min(max(offset, 0), scrollLimit)
}
