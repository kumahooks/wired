package metatags

// visibleButtons returns the card's button row, in render order.
func (model *Model) visibleButtons() []button {
	return []button{
		{label: editButtonLabel, action: editMetatagsAction},
		{label: musicBrainzButtonLabel, action: musicBrainzMetatagsAction},
	}
}

// currentButton returns the button under the cursor.
func (model *Model) currentButton() button {
	return model.visibleButtons()[model.clampedCursorPosition()]
}

// clampedCursorPosition returns the stored cursor clamped into the button row.
func (model *Model) clampedCursorPosition() int {
	return min(max(model.cursorPosition, 0), len(model.visibleButtons())-1)
}

// moveCursor shifts the focused button by delta, wrapping over the button row.
func (model *Model) moveCursor(delta int) {
	buttonCount := len(model.visibleButtons())
	model.cursorPosition = (model.clampedCursorPosition() + delta + buttonCount) % buttonCount
}
