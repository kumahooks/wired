// Package lastfm implements a view responsible for showing data and actions related to the user's last.fm account.
package lastfm

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// New returns a Model with the default theme.
func New(defaultKeyMap keymap.KeyMap) *Model {
	return &Model{
		buttons: []button{
			{label: authGetTokenLabel, action: authGetTokenAction},
			{label: authCancelGetTokenLabel, action: authCancelGetTokenAction},
			{label: authEraseSessionLabel, action: authEraseSessionAction},
		},
		keyMap: defaultKeyMap,
		style:  newStyle(theme.Default()),
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

// ApplyKeyMap stores the keymap used for the buttons actions on the view.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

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
		if len(model.buttons) == 0 {
			return action.NoAction{}
		}

		switch model.buttons[model.cursorPosition].action {
		case authGetTokenAction:
			return action.OpenConfirmDialogAction{
				Text:          getTokenDialogText,
				ConfirmLabel:  scanDialogConfirmLabel,
				CancelLabel:   scanDialogCancelLabel,
				ConfirmAction: action.DiscoverLibraryFullAction{},
			}
		case authCancelGetTokenAction:
			return action.OpenConfirmDialogAction{
				Text:          cancelGetTokenDialogText,
				ConfirmLabel:  scanDialogConfirmLabel,
				CancelLabel:   scanDialogCancelLabel,
				ConfirmAction: action.DiscoverLibraryNewAction{},
			}
		case authEraseSessionAction:
			return action.OpenConfirmDialogAction{
				Text:          eraseSessionDialogText,
				ConfirmLabel:  scanDialogConfirmLabel,
				CancelLabel:   scanDialogCancelLabel,
				ConfirmAction: action.DiscoverLibraryNewAction{},
			}
		}
	}

	return action.NoAction{}
}
