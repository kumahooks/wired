package playlist

import "wired/internal/app/components/card"

// moveCursorVertically moves the queue card's cursor by delta rows, wrapping within the card's rows.
func (model *Model) moveCursorVertically(delta int) {
	playlistCard := &model.playlistCard
	rowCount := len(playlistCard.rows)
	if rowCount == 0 {
		return
	}

	// the cursor always owns a selection when rows exist, so an unselected cursor seeds onto the first row.
	if playlistCard.cursor < 0 {
		playlistCard.cursor = 0
	} else {
		playlistCard.cursor = ((playlistCard.cursor+delta)%rowCount + rowCount) % rowCount
	}
	playlistCard.cursorKey = rowKeyAt(playlistCard.rows, playlistCard.cursor)

	playlistCard.card.SetFocusedRow(playlistCard.cursor)
}

// cyclePlayMode advances the play mode to the next one.
func (model *Model) cyclePlayMode() {
	model.playMode = playMode((int(model.playMode) + 1) % playModeCount)
	model.playlistCard.card.SetBottomTexts(
		[]string{
			playModeLabel(model.playMode),
			repeatModeLabel(model.repeatMode),
			queueLabel(len(model.playlistQueue)),
		},
		card.RightToLeft,
	)
}

// cycleRepeatMode advances the repeat mode to the next one.
func (model *Model) cycleRepeatMode() {
	model.repeatMode = repeatMode((int(model.repeatMode) + 1) % repeatModeCount)
	model.playlistCard.card.SetBottomTexts(
		[]string{
			playModeLabel(model.playMode),
			repeatModeLabel(model.repeatMode),
			queueLabel(len(model.playlistQueue)),
		},
		card.RightToLeft,
	)
}
