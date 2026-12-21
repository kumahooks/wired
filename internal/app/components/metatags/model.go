// Package metatags implements a view responsible for showing data and actions related to an audio file's metatags.
package metatags

import (
	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/metatagfields"
	"wired/internal/core/theme"
)

// New returns a Model with the default theme.
func New(defaultKeyMap keymap.KeyMap) *Model {
	return &Model{
		focusedField: metatagfields.NoFieldKey,
		keyMap:       defaultKeyMap,
		style:        newStyle(theme.Default()),
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)

	for key, editInput := range model.editInputs {
		editInput.input.SetStyles(model.style.textInput)
		model.editInputs[key] = editInput
	}
}

// ApplyKeyMap stores the keymap used for navigation and button selection.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// Open swaps the track the card shows, resets it to display mode, and resets the button cursor.
func (model *Model) Open(trackPath string, metatags audio.Metatags) {
	model.metatags = metatags
	model.trackRows, model.releaseRows = metatagfields.DisplayRows(metatags)
	model.trackPath = trackPath
	model.cancelEditing()
}

// IsEditing reports whether the card is in edit mode.
func (model *Model) IsEditing() bool {
	return model.mode == editingMode
}

// TrackPath returns the file the card is showing.
func (model *Model) TrackPath() string {
	return model.trackPath
}

// Metatags returns a copy of the properties the card is showing.
func (model *Model) Metatags() audio.Metatags {
	return model.metatags.Clone()
}

// HandleMessage handles keyboard navigation, button selection, and the edit inputs.
func (model *Model) HandleMessage(message tea.Msg) action.Action {
	switch message := message.(type) {
	case tea.KeyPressMsg:
		if model.mode == editingMode {
			return model.handleEditKeyPress(message)
		}

		return model.handleDisplayKeyPress(message)
	case tea.PasteMsg, cursor.BlinkMsg:
		if model.mode != editingMode {
			return action.NoAction{}
		}

		return model.updateFocusedInput(message)
	default:
		return action.NoAction{}
	}
}

// handleDisplayKeyPress handles button navigation and selection in display mode.
func (model *Model) handleDisplayKeyPress(keyPress tea.KeyPressMsg) action.Action {
	switch {
	case key.Matches(keyPress, model.keyMap.MoveLeft):
		model.moveDisplayFocus(-1)
	case key.Matches(keyPress, model.keyMap.MoveRight):
		model.moveDisplayFocus(1)
	case key.Matches(keyPress, model.keyMap.Select):
		switch model.currentButton().action {
		case editMetatagsAction:
			return action.ActionCommand{Command: model.beginEditing()}
		case musicBrainzMetatagsAction:
			return action.MusicBrainzMetatagsAction{}
		}
	}

	return action.NoAction{}
}

// handleEditKeyPress handles field navigation, the save/cancel buttons, and typing.
func (model *Model) handleEditKeyPress(keyPress tea.KeyPressMsg) action.Action {
	switch {
	case key.Matches(keyPress, model.keyMap.PreviousField):
		return action.ActionCommand{Command: model.moveEditFocus(-1)}
	case key.Matches(keyPress, model.keyMap.NextField):
		return action.ActionCommand{Command: model.moveEditFocus(1)}
	case key.Matches(keyPress, model.keyMap.GoBack):
		model.cancelEditing()
		return action.NoAction{}
	case key.Matches(keyPress, model.keyMap.Select):
		if model.focusedField == metatagfields.NoFieldKey {
			return model.activateButton(model.currentButton())
		}

		return model.updateFocusedInput(keyPress)
	case key.Matches(keyPress, model.keyMap.MoveLeft):
		if model.focusedField == metatagfields.NoFieldKey {
			model.moveDisplayFocus(-1)
			return action.NoAction{}
		}

		return model.updateFocusedInput(keyPress)
	case key.Matches(keyPress, model.keyMap.MoveRight):
		if model.focusedField == metatagfields.NoFieldKey {
			model.moveDisplayFocus(1)
			return action.NoAction{}
		}

		return model.updateFocusedInput(keyPress)
	default:
		return model.updateFocusedInput(keyPress)
	}
}
