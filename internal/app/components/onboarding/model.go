// Package onboarding implements the onboarding card overlay.
package onboarding

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// New returns a Model seeded with the given keymap and the default theme.
func New(defaultKeyMap keymap.KeyMap) *Model {
	return &Model{
		keyMap:     defaultKeyMap,
		configPath: resolvedConfigPath(),
		style:      newStyle(theme.Default()),
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

// ApplyKeyMap stores the keymap used for page navigation and the button selection.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// Open resets the onboarding to its first page.
func (model *Model) Open() {
	model.pageIndex = 0
}

// HandleMessage changes the page on the horizontal movement keys and opens the disable confirmation on select.
func (model *Model) HandleMessage(message tea.Msg) action.Action {
	keyPress, ok := message.(tea.KeyPressMsg)
	if !ok {
		return action.NoAction{}
	}

	switch {
	case key.Matches(keyPress, model.keyMap.MoveLeft):
		model.movePage(-1)
	case key.Matches(keyPress, model.keyMap.MoveRight):
		model.movePage(1)
	case key.Matches(keyPress, model.keyMap.Select):
		return action.OpenConfirmDialogAction{
			Text:          disableDialogText,
			ConfirmLabel:  dialogConfirmLabel,
			CancelLabel:   dialogCancelLabel,
			ConfirmAction: action.DisableOnboardingAction{},
		}
	}

	return action.NoAction{}
}
