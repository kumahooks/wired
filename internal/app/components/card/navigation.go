package card

// ensureFocusedRowVisible returns the scroll offset that keeps the focused row within a window of the given inner
// height, given the card's current offset.
func ensureFocusedRowVisible(currentOffset int, focusedRow int, rowCount int, innerHeight int) int {
	if focusedRow < currentOffset {
		currentOffset = focusedRow
	} else if focusedRow >= currentOffset+innerHeight {
		currentOffset = focusedRow - innerHeight + 1
	}

	return min(max(currentOffset, 0), max(rowCount-innerHeight, 0))
}
