package library

// moveCursorHorizontally shifts the card focus by delta.
func (model *Model) moveCursorHorizontally(delta int) {
	model.focusedCard = min(max(model.focusedCard+delta, 0), len(model.cards)-1)

	// a card without a selection lands on its first row.
	if model.cards[model.focusedCard].cursor < 0 {
		model.cards[model.focusedCard].cursor = 0
	}

	model.RefreshRows()
}

// moveCursorVertically shifts the focused card's cursor within its rows, wrapping at the edges. A cursor without a
// selection starts one, moving down selects the first row, and moving up selects the last.
func (model *Model) moveCursorVertically(delta int) {
	rowCount := model.focusedCardRowCount()
	if rowCount == 0 {
		return
	}

	focusedCard := &model.cards[model.focusedCard]
	previousSelection := model.selectedMainCardKey()
	if focusedCard.cursor < 0 {
		if delta > 0 {
			focusedCard.cursor = 0
		} else {
			focusedCard.cursor = rowCount - 1
		}
	} else {
		focusedCard.cursor = (focusedCard.cursor + delta + rowCount) % rowCount
	}

	// when the main card's selection changes, the second card's content changes entirely, so it loses its selection.
	if model.focusedCard == 0 && model.selectedMainCardKey() != previousSelection {
		model.secondCard().cursor = -1
	}

	model.RefreshRows()
}

// toggleExpansion expands or collapses the album row under the second card's cursor, or collapses the owning album when
// the cursor is on a child row. In both cases the cursor lands on the album row.
func (model *Model) toggleExpansion() {
	// there's no expansion logic within the main card, only the second one.
	if model.focusedCard != 1 || model.mode != artistList {
		return
	}

	secondCard := model.secondCard()
	albumKey, ok := model.albumKeyAtRow(secondCard.cursor)
	if !ok {
		return
	}

	secondCard.expanded[albumKey] = !secondCard.expanded[albumKey]
	secondCard.cursor = model.albumRowIndexOf(albumKey)

	model.RefreshRows()
}

// focusedCardRowCount returns the focused card's rows count, including expanded children if any.
func (model *Model) focusedCardRowCount() int {
	if model.focusedCard == 0 {
		return len(model.mainCard().card.Rows())
	}

	return len(model.secondCard().card.Rows())
}

// selectedMainCardKey returns the row text under the main card's cursor: the artist name in artist mode, the album key
// in album mode. A main card without a selection returns an empty text.
func (model *Model) selectedMainCardKey() string {
	rowsTexts := model.mainCardRowsTexts()
	cursor := model.mainCard().cursor
	if cursor < 0 || len(rowsTexts) == 0 {
		return ""
	}

	return rowsTexts[min(cursor, len(rowsTexts)-1)]
}

// albumKeyAtRow returns the album key owning the given row index on the second card. Child rows resolve to their parent album's key.
func (model *Model) albumKeyAtRow(rowIndex int) (string, bool) {
	secondCard := model.secondCard()
	rows := secondCard.card.Rows()
	if rowIndex < 0 || rowIndex >= len(rows) || len(secondCard.albumKeys) == 0 {
		return "", false
	}

	if rows[rowIndex].Indent == 0 {
		albumIndex, ok := model.albumIndexAtRow(rowIndex)
		if !ok {
			return "", false
		}

		return secondCard.albumKeys[albumIndex], true
	}

	// a child row resolves to the album row above it, so walk back to the nearest unindented row.
	for index := rowIndex; index >= 0; index-- {
		if rows[index].Indent == 0 {
			albumIndex, ok := model.albumIndexAtRow(index)
			if !ok {
				return "", false
			}

			return secondCard.albumKeys[albumIndex], true
		}
	}

	return "", false
}

// albumIndexAtRow returns the index into the second card's albumKeys slice for the unindented album row at the given row index:
// the count of unindented rows up to and including it. A rowIndex outside the rows returns false.
func (model *Model) albumIndexAtRow(rowIndex int) (int, bool) {
	albumIndex := 0

	rows := model.secondCard().card.Rows()
	if rowIndex < 0 || rowIndex >= len(rows) {
		return 0, false
	}

	for index := 0; index <= rowIndex; index++ {
		if rows[index].Indent == 0 {
			albumIndex++
		}
	}

	return albumIndex - 1, true
}

// albumRowIndexOf returns the row index of the given album's row on the second card, derived from the album keys and the current expansion state.
func (model *Model) albumRowIndexOf(albumKey string) int {
	secondCard := model.secondCard()
	rowIndex := 0

	for _, key := range secondCard.albumKeys {
		if key == albumKey {
			return rowIndex
		}

		rowIndex++
		if secondCard.expanded[key] {
			rowIndex += len(model.library.ByAlbum[key])
		}
	}

	return rowIndex
}
