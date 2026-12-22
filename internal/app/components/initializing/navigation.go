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
	oldest, newestTop := model.logBounds()
	currentTop := model.currentLogTop(oldest, newestTop)

	offset := min(max(int(currentTop-oldest)-delta, 0), int(newestTop-oldest))
	model.setLogTop(oldest+uint64(offset), newestTop)
}

// moveLogScrollToHead jumps the log viewport to the oldest log lines.
func (model *Model) moveLogScrollToHead() {
	oldest, newestTop := model.logBounds()
	model.setLogTop(oldest, newestTop)
}

// moveLogScrollToTail jumps the log viewport back to the newest log lines and pins it to the tail.
func (model *Model) moveLogScrollToTail() {
	model.followTail = true
	model.logAnchor = 0
}

// logBounds returns the sequence number of the oldest log and the sequence number of the top log when the viewport is at the tail.
func (model *Model) logBounds() (oldest uint64, newestTop uint64) {
	oldest, next := model.logger.Bounds()
	if next-oldest <= uint64(maxVisibleLogLines) {
		return oldest, oldest
	}

	return oldest, next - uint64(maxVisibleLogLines)
}

// currentLogTop returns the sequence number of the oldest log currently shown by the viewport.
func (model *Model) currentLogTop(oldest uint64, newestTop uint64) uint64 {
	if model.followTail {
		return newestTop
	}
	if model.logAnchor < oldest {
		return oldest
	}
	if model.logAnchor > newestTop {
		return newestTop
	}

	return model.logAnchor
}

// setLogTop moves the viewport to top, returning to follow-tail mode when top is at the tail.
func (model *Model) setLogTop(top uint64, newestTop uint64) {
	if top >= newestTop {
		model.followTail = true
		model.logAnchor = 0
		return
	}

	model.followTail = false
	model.logAnchor = top
}
