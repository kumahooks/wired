package library

// moveCursorHorizontally shifts the horizontal cursor by delta.
func (model *Model) moveCursorHorizontally(delta int) {
	delta++
}

// moveCursorVertically shifts the vertical cursor within the current card's rows, re-stamping the focused row.
// TODO: with multipple cards this will change considerably to take into account the currently active card.
func (model *Model) moveCursorVertically(delta int) {
	rows := model.currentArtistAlbumCardRows()
	if len(rows) == 0 {
		return
	}

	model.artistAlbumCardCursorPosition = (model.artistAlbumCardCursorPosition + delta + len(rows)) % len(rows)

	// TODO: refreshing every move doesn't seem to be a great idea...
	model.RefreshRows()
}

// clampArtistAlbumCardCursor keeps the cursor inside the current row count.
func (model *Model) clampArtistAlbumCardCursor() {
	if len(model.currentArtistAlbumCardRows()) == 0 {
		model.artistAlbumCardCursorPosition = 0
		return
	}

	model.artistAlbumCardCursorPosition = min(
		max(model.artistAlbumCardCursorPosition, 0),
		len(model.currentArtistAlbumCardRows())-1,
	)
}
