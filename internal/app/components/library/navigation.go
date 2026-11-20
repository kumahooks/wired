package library

// moveCursorHorizontally shifts the card focus by delta, clamped to the cards list bounds.
func (model *Model) moveCursorHorizontally(delta int) {
	model.focusedCard = min(max(model.focusedCard+delta, 0), 1)

	// the album card without a selection lands on its first row.
	if model.focusedCard == 1 {
		model.albumCard.SeedSelection()
	}

	model.pushCards()
}

// moveCursorVertically shifts the focused card's cursor, wrapping at the edges. On the main card the album card's sections
// re-derive from the new selection, while on the album card its own cursor moves.
func (model *Model) moveCursorVertically(delta int) {
	// move the cursor within the albumCard.
	if model.focusedCard == 1 {
		model.albumCard.MoveCursor(delta)
		return
	}

	// re-derive the albumCard sections based on currently selected mainCard row.
	rowCount := len(model.mainCard.rows)
	if rowCount == 0 {
		return
	}

	if model.mainCard.cursor < 0 {
		if delta > 0 {
			model.mainCard.cursor = 0
		} else {
			model.mainCard.cursor = rowCount - 1
		}
	} else {
		model.mainCard.cursor = (model.mainCard.cursor + delta + rowCount) % rowCount
	}
	model.mainCard.cursorKey = rowKeyAt(model.mainCard.rows, model.mainCard.cursor)

	model.rebuildCards()
}
