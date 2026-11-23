// Package metatags implements a view responsible for showing data and actions related to an audio file's metatags.
package metatags

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// New returns a Model with the default theme.
func New(defaultKeyMap keymap.KeyMap) *Model {
	return &Model{
		keyMap: defaultKeyMap,
		style:  newStyle(theme.Default()),
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

// ApplyKeyMap stores the keymap used for button selection.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// Open swaps the tags the cards render and resets the button cursor.
func (model *Model) Open(metatags audio.FileMetatags) {
	model.trackRows, model.releaseRows = displayRows(metatags)
	model.cursorPosition = 0
}

// HandleMessage handles keyboard navigation and button selection.
func (model *Model) HandleMessage(message tea.Msg) action.Action {
	keyPress, ok := message.(tea.KeyPressMsg)
	if !ok {
		return action.NoAction{}
	}

	switch {
	case key.Matches(keyPress, model.keyMap.MoveLeft):
		model.moveCursor(-1)
	case key.Matches(keyPress, model.keyMap.MoveRight):
		model.moveCursor(1)
	case key.Matches(keyPress, model.keyMap.Select):
		switch model.currentButton().action {
		case editMetatagsAction:
			return action.FileMetatagsEditAction{}
		case musicBrainzMetatagsAction:
			return action.FileMetatagsMusicBrainzAction{}
		}
	}

	return action.NoAction{}
}
