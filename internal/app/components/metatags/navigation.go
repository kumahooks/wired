package metatags

import (
	tea "charm.land/bubbletea/v2"

	"wired/internal/core/metatagfields"
)

// visibleButtons returns the card's button row, in render order.
func (model *Model) visibleButtons() []button {
	switch model.mode {
	case editingMode:
		return []button{
			{label: saveButtonLabel, action: saveMetatagsAction},
			{label: cancelButtonLabel, action: cancelMetatagsAction},
		}
	default:
		return []button{
			{label: editButtonLabel, action: editMetatagsAction},
			{label: musicBrainzButtonLabel, action: musicBrainzMetatagsAction},
		}
	}
}

// clampedCursorPosition returns the stored cursor clamped into the button row.
func (model *Model) clampedCursorPosition() int {
	visibleButtons := model.visibleButtons()
	if len(visibleButtons) == 0 {
		return 0
	}

	return min(max(model.cursorPosition, 0), len(visibleButtons)-1)
}

// currentButton returns the button under the cursor.
func (model *Model) currentButton() button {
	return model.visibleButtons()[model.clampedCursorPosition()]
}

// focusedButtonPosition returns the button under the cursor, or -1 when a field holds the focus.
func (model *Model) focusedButtonPosition() int {
	if model.mode == editingMode && model.focusedField != metatagfields.NoFieldKey {
		return -1
	}

	return model.clampedCursorPosition()
}

// moveDisplayFocus shifts the focused button by delta, wrapping over the button row.
func (model *Model) moveDisplayFocus(delta int) {
	buttonCount := len(model.visibleButtons())
	model.cursorPosition = (model.clampedCursorPosition() + delta + buttonCount) % buttonCount
}

// editFieldPosition returns key's position in editOrder, or -1 when absent.
func (model *Model) editFieldPosition(key metatagfields.FieldKey) int {
	for position, orderedKey := range model.editOrder {
		if orderedKey == key {
			return position
		}
	}

	return -1
}

// moveEditFocus shifts the focus by delta, wrapping over the edit inputs and the buttons.
func (model *Model) moveEditFocus(delta int) tea.Cmd {
	fieldCount := len(model.editOrder)
	buttonCount := len(model.visibleButtons())

	// The inputs own the focus first.
	if model.focusedField != metatagfields.NoFieldKey {
		nextPosition := model.editFieldPosition(model.focusedField) + delta
		if nextPosition >= 0 && nextPosition < fieldCount {
			model.focusedField = model.editOrder[nextPosition]
			return model.syncInputFocus()
		}

		model.focusedField = metatagfields.NoFieldKey
		if delta > 0 {
			model.cursorPosition = 0
		} else {
			model.cursorPosition = buttonCount - 1
		}

		return model.syncInputFocus()
	}

	// The button row hands the focus back to the input fields.
	nextButton := model.cursorPosition + delta
	if nextButton >= 0 && nextButton < buttonCount {
		model.cursorPosition = nextButton
		return nil
	}

	if delta > 0 {
		model.focusedField = model.editOrder[0]
	} else {
		model.focusedField = model.editOrder[fieldCount-1]
	}

	return model.syncInputFocus()
}
