package initializing

// visibleButtons returns the buttons rendered and navigable in the current mode.
func (model *Model) visibleButtons() []button {
	switch model.mode {
	case modeConfigError:
		return []button{
			{label: reloadConfigButtonLabel, action: reloadConfigAction},
			{label: openConfigDirectoryButtonLabel, action: openConfigDirectoryAction},
			{label: proceedButtonLabel, action: proceedAction},
		}
	default:
		return []button{
			{label: proceedButtonLabel, action: proceedAction},
			{label: openConfigDirectoryButtonLabel, action: openConfigDirectoryAction},
		}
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

// moveCursor shifts the selected button by delta, wrapping over the buttons visible in the current mode.
func (model *Model) moveCursor(delta int) {
	buttonCount := len(model.visibleButtons())
	model.cursorPosition = (model.clampedCursorPosition() + delta + buttonCount) % buttonCount
}

// moveLogScroll shifts the log viewport by delta lines, clamping between the oldest line and the tail.
func (model *Model) moveLogScroll(delta int) {
	maxOffset := model.maxLogScrollOffset()

	nextOffset := model.scrollOffset + delta
	if nextOffset < 0 {
		nextOffset = 0
	}
	if nextOffset > maxOffset {
		nextOffset = maxOffset
	}

	model.scrollOffset = nextOffset
}

// moveLogScrollToHead jumps the log viewport to the oldest log lines.
func (model *Model) moveLogScrollToHead() {
	model.scrollOffset = model.maxLogScrollOffset()
}

// moveLogScrollToTail jumps the log viewport back to the newest log lines.
func (model *Model) moveLogScrollToTail() {
	model.scrollOffset = 0
}

// maxLogScrollOffset returns the largest valid scroll offset, which is zero when the buffer fits the viewport.
func (model *Model) maxLogScrollOffset() int {
	maxOffset := len(model.logLines) - maxVisibleLogLines
	if maxOffset < 0 {
		maxOffset = 0
	}

	return maxOffset
}
