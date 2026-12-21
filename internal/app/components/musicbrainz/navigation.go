package musicbrainz

import (
	"wired/internal/core/metatagfields"
)

// visibleButtons returns the card's button row, in render order.
func (model *Model) visibleButtons() []button {
	if model.mode != reviewMode {
		return nil
	}

	return []button{
		{label: applyButtonLabel, action: applyAction},
		{label: cancelButtonLabel, action: cancelAction},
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

// focusedButtonPosition returns the button under the cursor, or a negative position when a field holds the focus.
func (model *Model) focusedButtonPosition() int {
	if model.focusedField != metatagfields.NoFieldKey {
		return -1
	}

	return model.clampedCursorPosition()
}

// moveButtonFocus shifts the focused button by delta, wrapping over the button row.
func (model *Model) moveButtonFocus(delta int) {
	buttonCount := len(model.visibleButtons())
	if buttonCount == 0 {
		return
	}

	model.cursorPosition = (model.clampedCursorPosition() + delta + buttonCount) % buttonCount
}

// moveReviewFocus shifts the focus by delta over the diff fields and the buttons, wrapping around.
func (model *Model) moveReviewFocus(delta int) {
	fieldCount := len(model.diffs)
	buttonCount := len(model.visibleButtons())
	if fieldCount == 0 {
		return
	}

	// The diff fields own the focus first.
	if model.focusedField != metatagfields.NoFieldKey {
		nextPosition := model.reviewFieldPosition(model.focusedField) + delta
		if nextPosition >= 0 && nextPosition < fieldCount {
			model.focusedField = model.diffs[nextPosition].key
			return
		}

		model.focusedField = metatagfields.NoFieldKey
		if delta > 0 {
			model.cursorPosition = 0
		} else {
			model.cursorPosition = buttonCount - 1
		}

		return
	}

	// The button row hands the focus back to the diff fields.
	nextButton := model.cursorPosition + delta
	if nextButton >= 0 && nextButton < buttonCount {
		model.cursorPosition = nextButton
		return
	}

	if delta > 0 {
		model.focusedField = model.diffs[0].key
	} else {
		model.focusedField = model.diffs[fieldCount-1].key
	}
}

// reviewFieldPosition returns key's position among the diff fields, or a negative position when absent.
func (model *Model) reviewFieldPosition(fieldKey metatagfields.FieldKey) int {
	for position, diff := range model.diffs {
		if diff.key == fieldKey {
			return position
		}
	}

	return -1
}
