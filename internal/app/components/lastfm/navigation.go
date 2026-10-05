package lastfm

// visibleButtons returns the buttons rendered and navigable in the client's current auth state.
func (model *Model) visibleButtons() []button {
	switch {
	case model.scrobbleClient.IsAuthenticating():
		return []button{{label: authCancelGetTokenLabel, action: authAbortGetTokenAction}}
	case model.scrobbleClient.IsAuthenticated():
		return []button{
			{label: authGetTokenLabel, action: authGetTokenAction},
			{label: authEraseSessionLabel, action: authClearSessionAction},
		}
	default:
		return []button{{label: authGetTokenLabel, action: authGetTokenAction}}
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

// moveCursor shifts the selected button by delta, wrapping over the buttons visible in the current auth state.
func (model *Model) moveCursor(delta int) {
	buttonCount := len(model.visibleButtons())
	model.cursorPosition = (model.clampedCursorPosition() + delta + buttonCount) % buttonCount
}
