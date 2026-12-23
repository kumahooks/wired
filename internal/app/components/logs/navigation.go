package logs

// moveCursorVertically moves the log row cursor by delta rows, wrapping within the card's rows.
func (model *Model) moveCursorVertically(delta int) {
	rowCount := len(model.rows)
	if rowCount == 0 {
		return
	}

	// the cursor always owns a selection when rows exist, so an unselected cursor seeds onto the first row.
	if model.cursor < 0 {
		model.cursor = 0
	} else {
		model.cursor = ((model.cursor+delta)%rowCount + rowCount) % rowCount
	}
	model.cursorKey = rowKeyAt(model.rows, model.cursor)
	model.followTail = model.cursor == rowCount-1

	model.card.SetFocusedRow(model.cursor)
}
