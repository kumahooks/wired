package library

// moveCursorHorizontally shifts the card focus by delta, clamped to the cards list bounds.
func (model *Model) moveCursorHorizontally(delta int) {
	model.focusedCard = min(max(model.focusedCard+delta, 0), len(model.cards)-1)

	// a card without a selection lands on its first row.
	if model.cards[model.focusedCard].cursor < 0 && model.focusedCardRowCount() > 0 {
		model.cards[model.focusedCard].cursor = 0
		model.cards[model.focusedCard].cursorKey = rowKeyAt(model.cards[model.focusedCard].rows, 0)
	}

	model.pushCards()
}

// moveCursorVertically shifts the focused card's cursor within its rows, wrapping at the edges. A cursor without a
// selection starts one, moving down selects the first row, and moving up selects the last.
func (model *Model) moveCursorVertically(delta int) {
	rowCount := model.focusedCardRowCount()
	if rowCount == 0 {
		return
	}

	focusedCard := &model.cards[model.focusedCard]
	if focusedCard.cursor < 0 {
		if delta > 0 {
			focusedCard.cursor = 0
		} else {
			focusedCard.cursor = rowCount - 1
		}
	} else {
		focusedCard.cursor = (focusedCard.cursor + delta + rowCount) % rowCount
	}
	focusedCard.cursorKey = rowKeyAt(focusedCard.rows, focusedCard.cursor)

	// when the main card's selection changes, the second card's content changes entirely.
	if model.focusedCard == 0 {
		model.rebuildCards()
		return
	}

	model.pushCards()
}

// toggleExpansion expands or collapses the album row under the second card's cursor, or collapses the owning album when
// the cursor is on a child row. In both cases the cursor lands on the album row.
func (model *Model) toggleExpansion() {
	// there's no expansion logic within the main card, only the second one.
	if model.focusedCard != 1 || model.mode != artistList {
		return
	}

	secondCard := model.secondCard()
	albumKey, ok := model.albumKeyAtRow()
	if !ok {
		return
	}

	secondCard.expanded[albumKey] = !secondCard.expanded[albumKey]

	// the cursor lands on the album row itself.
	secondCard.cursorKey = albumKey
	model.rebuildCards()
}

// focusedCardRowCount returns the focused card's rows count, including expanded children if any.
func (model *Model) focusedCardRowCount() int {
	return len(model.cards[model.focusedCard].rows)
}

// albumKeyAtRow returns the album key owning the second card's cursor row. Child rows resolve to their parent album's key.
func (model *Model) albumKeyAtRow() (string, bool) {
	secondCard := model.secondCard()
	if secondCard.cursor < 0 || secondCard.cursor >= len(secondCard.rows) {
		return "", false
	}

	// a child row resolves to the album row above it, so walk back to the nearest unindented row.
	for index := secondCard.cursor; index >= 0; index-- {
		if secondCard.rows[index].Indent == 0 {
			return secondCard.rows[index].Key, true
		}
	}

	return "", false
}
