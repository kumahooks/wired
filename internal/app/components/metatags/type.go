package metatags

import (
	"wired/internal/core/keymap"
)

// actionButton maps a button to the action it produces on select.
type actionButton int

const (
	editMetatagsAction actionButton = iota
	musicBrainzMetatagsAction
)

// button is a selectable action rendered in the button row.
type button struct {
	label  string
	action actionButton
}

// tagRow is a curated tag ready for render.
type tagRow struct {
	label string
	value string
}

// Model holds the file metatags view state.
type Model struct {
	trackRows   []tagRow // the tags rendered in the "Track" card.
	releaseRows []tagRow // the tags rendered in the "Release" card.

	// cursorPosition indexes the focused button in the button row.
	cursorPosition int

	// keyMap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
