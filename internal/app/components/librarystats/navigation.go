package librarystats

// visibleButtons returns the buttons rendered and navigable in the view.
func (model *Model) visibleButtons() []button {
	return []button{
		{label: scanFullButtonLabel, action: scanFullLibraryAction},
		{label: scanNewButtonLabel, action: scanNewLibraryAction},
		{label: openConfigDirectoryButtonLabel, action: openConfigDirectoryAction},
	}
}

// clampedCursorPosition returns the stored cursor clamped into the visible button range.
func (model *Model) clampedCursorPosition() int {
	return min(model.cursorPosition, len(model.visibleButtons())-1)
}

// currentButton returns the button under the clamped cursor.
func (model *Model) currentButton() button {
	return model.visibleButtons()[model.clampedCursorPosition()]
}

// moveCursor shifts the selected button by delta, wrapping over the buttons visible in the view.
func (model *Model) moveCursor(delta int) {
	buttonCount := len(model.visibleButtons())
	model.cursorPosition = (model.clampedCursorPosition() + delta + buttonCount) % buttonCount
}
