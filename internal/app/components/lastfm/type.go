package lastfm

import "wired/internal/core/keymap"

// actionButton maps a button to the action it produces on select.
type actionButton int

const (
	authGetTokenAction actionButton = iota
	authCancelGetTokenAction
	authEraseSessionAction
)

// button is a selectable action rendered in the button row.
type button struct {
	label  string
	action actionButton
}

// Model holds the library stats view state and data.
type Model struct {
	// buttons is the full set of selectable button actions.
	buttons        []button
	cursorPosition int

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
