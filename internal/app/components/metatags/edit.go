package metatags

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"wired/internal/app/action"
	"wired/internal/core/metatagfields"
)

// beginEditing builds the edit fields and their inputs, and gives the first input focus.
func (model *Model) beginEditing() tea.Cmd {
	fields, editOrder := metatagfields.EditableFields(model.metatags)
	model.editInputs = make(map[metatagfields.FieldKey]editInput, len(fields))
	model.editOrder = editOrder

	for _, key := range editOrder {
		field := fields[key]

		input := textinput.New()
		input.Prompt = ""
		input.Placeholder = emptyValueText
		input.CharLimit = field.Mask.CharLimit()
		input.SetStyles(model.style.textInput)
		input.SetValue(field.Value)
		input.Blur()

		model.editInputs[key] = editInput{field: field, input: input}
	}

	model.mode = editingMode
	inputWidth := editInputWidth(model.naturalContentWidth())
	for _, key := range editOrder {
		editInput := model.editInputs[key]
		editInput.input.SetWidth(editDisplayWidth(editInput.input.Value(), inputWidth))
		model.editInputs[key] = editInput
	}

	model.cursorPosition = 0
	model.focusedField = editOrder[0]

	return model.syncInputFocus()
}

// cancelEditing discards the draft, returns to display mode, and resets the focus to the first button.
func (model *Model) cancelEditing() {
	for key, editInput := range model.editInputs {
		editInput.input.Blur()
		model.editInputs[key] = editInput
	}

	model.editInputs = nil
	model.editOrder = nil
	model.mode = displayMode
	model.cursorPosition = 0
	model.focusedField = metatagfields.NoFieldKey
}

// save validates the draft and returns the changed properties for the root to persist.
func (model *Model) save() action.Action {
	validationErrors := model.validationErrors()
	if len(validationErrors) > 0 {
		return model.rejectSave(validationErrors)
	}

	propertyChanges := model.changes()
	if len(propertyChanges) == 0 {
		model.cancelEditing()
		return action.NoAction{}
	}

	return action.MetatagsSaveAction{
		TrackPath: model.trackPath,
		Changes:   propertyChanges,
	}
}

// rejectSave focuses the first invalid field and returns the reasons the draft was not saved.
func (model *Model) rejectSave(validationErrors []validationError) action.Action {
	messages := make([]string, 0, len(validationErrors))
	for _, validationError := range validationErrors {
		messages = append(messages, validationError.message)
	}

	model.focusedField = validationErrors[0].fieldKey
	focusCommand := model.syncInputFocus()

	return action.MetatagsValidationFailedAction{
		Messages: messages,
		Command:  focusCommand,
	}
}

// activateButton produces the action of the selected button.
func (model *Model) activateButton(selectedButton button) action.Action {
	switch selectedButton.action {
	case saveMetatagsAction:
		return model.save()
	case cancelMetatagsAction:
		model.cancelEditing()
	}

	return action.NoAction{}
}

// syncInputFocus points the inputs' focus at the focused field and returns its command.
func (model *Model) syncInputFocus() tea.Cmd {
	var focusCommand tea.Cmd

	for key, editInput := range model.editInputs {
		if key == model.focusedField {
			focusCommand = editInput.input.Focus()
			editInput.input.CursorEnd()
			model.editInputs[key] = editInput

			continue
		}

		editInput.input.Blur()
		model.editInputs[key] = editInput
	}

	return focusCommand
}

// updateFocusedInput forwards a message to the focused input and returns its command, if any.
func (model *Model) updateFocusedInput(message tea.Msg) action.Action {
	editInput, exists := model.editInputs[model.focusedField]
	if !exists {
		return action.NoAction{}
	}

	// The mask drops the special characters before they reach the input.
	filteredMessage := filterMaskMessage(editInput.field.Mask, message)
	if filteredMessage == nil {
		return action.NoAction{}
	}

	valueBeforeUpdate := editInput.input.Value()

	input, command := editInput.input.Update(filteredMessage)
	editInput.input = input
	model.editInputs[model.focusedField] = editInput

	if editInput.input.Value() != valueBeforeUpdate {
		model.formatFocusedInput()
	}

	model.syncInputWidth()

	return action.ActionCommand{Command: command}
}

// syncInputWidth sizes the focused input to its value and recomputes its scroll window.
func (model *Model) syncInputWidth() {
	editInput := model.editInputs[model.focusedField]

	width := editDisplayWidth(editInput.input.Value(), editInputWidth(model.naturalContentWidth()))
	if editInput.input.Width() == width {
		return
	}

	position := editInput.input.Position()
	editInput.input.SetWidth(width)
	editInput.input.SetCursor(position)

	model.editInputs[model.focusedField] = editInput
}

// formatFocusedInput rewrites the focused input into its mask's display form and keeps the cursor on its digit.
func (model *Model) formatFocusedInput() {
	editInput := model.editInputs[model.focusedField]
	field := editInput.field

	inputValue := editInput.input.Value()
	formattedValue := field.Mask.Format(inputValue)
	if formattedValue == inputValue {
		return
	}

	digitOffset := metatagfields.DigitsBeforePosition(inputValue, editInput.input.Position())
	editInput.input.SetValue(formattedValue)
	editInput.input.SetCursor(metatagfields.PositionAfterDigits(formattedValue, digitOffset))

	model.editInputs[model.focusedField] = editInput
}

// editDisplayWidth returns the width the input takes to right-align its value, leaving one cell for the cursor.
func editDisplayWidth(value string, maxWidth int) int {
	return min(max(lipgloss.Width(value), lipgloss.Width(emptyValueText)), maxWidth-1)
}

// editInputWidth returns the columns an edit input fills beside its label.
func editInputWidth(contentWidth int) int {
	return max(contentWidth-borderWidth-labelColumnWidth-fieldValueLeftPadding, 1)
}
