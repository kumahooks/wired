package lastfm

import (
	"charm.land/bubbles/v2/spinner"

	"wired/internal/core/keymap"
	"wired/internal/core/scrobble"
)

// actionButton maps a button to the action it produces on select.
type actionButton int

const (
	authGetTokenAction actionButton = iota
	authAbortGetTokenAction
	authClearSessionAction
)

// button is a selectable action rendered in the button row.
type button struct {
	label  string
	action actionButton
}

// Model holds the last.fm account view state.
type Model struct {
	// scrobbleClient points at the orchestrator's owned last.fm client.
	scrobbleClient *scrobble.Client

	// cursorPosition indexes the buttons visible in the current auth state.
	cursorPosition int

	// spinner animates the "authenticating" status lines while a get-token request is ongoing.
	spinner spinner.Model

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
