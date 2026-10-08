// Package lastfm implements a view responsible for showing data and actions related to the user's last.fm account.
package lastfm

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/core/keymap"
	"wired/internal/core/scrobble"
	"wired/internal/core/theme"
)

// New returns a Model with the default theme, pointed at the shared last.fm client.
func New(defaultKeyMap keymap.KeyMap, scrobbleClient *scrobble.Client) *Model {
	style := newStyle(theme.Default())

	return &Model{
		scrobbleClient: scrobbleClient,
		spinner:        spinner.New(spinner.WithSpinner(spinner.Jump), spinner.WithStyle(style.muted)),
		keyMap:         defaultKeyMap,
		style:          style,
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
	model.spinner.Style = model.style.muted
}

// ApplyKeyMap stores the keymap used for the buttons actions on the view.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// Open resets the overlay's cursor position.
func (model *Model) Open() {
	model.cursorPosition = 0
}

// StartSpinnerTick arms the spinner's frame chain while an authentication is happening.
func (model *Model) StartSpinnerTick() tea.Cmd {
	return model.spinner.Tick
}

// UpdateSpinner feeds a spinner tick into the component's spinner, forwarding the next frame command.
func (model *Model) UpdateSpinner(message spinner.TickMsg) tea.Cmd {
	if !model.scrobbleClient.IsAuthenticating() {
		return nil
	}

	updatedSpinner, command := model.spinner.Update(message)
	model.spinner = updatedSpinner

	return command
}

// HandleMessage handles keyboard navigation and selection for the button row.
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
		case authGetTokenAction:
			return action.OpenConfirmDialogAction{
				Text:          getTokenDialogText,
				ConfirmLabel:  dialogConfirmLabel,
				CancelLabel:   dialogCancelLabel,
				ConfirmAction: action.LastfmAuthGetTokenAction{},
			}
		case authAbortGetTokenAction:
			return action.OpenConfirmDialogAction{
				Text:          cancelGetTokenDialogText,
				ConfirmLabel:  dialogConfirmLabel,
				CancelLabel:   dialogCancelLabel,
				ConfirmAction: action.LastfmAuthAbortGetTokenAction{},
			}
		case authClearSessionAction:
			return action.OpenConfirmDialogAction{
				Text:          clearSessionDialogText,
				ConfirmLabel:  dialogConfirmLabel,
				CancelLabel:   dialogCancelLabel,
				ConfirmAction: action.LastfmAuthClearSessionAction{},
			}
		}
	}

	return action.NoAction{}
}
