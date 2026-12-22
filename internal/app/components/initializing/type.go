package initializing

import (
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
)

// actionButton maps a button to the action it produces on select.
type actionButton int

const (
	reloadConfigAction actionButton = iota
	openConfigDirectoryAction
	proceedAction
)

// button is a selectable action rendered in the button row.
type button struct {
	label  string
	action actionButton
}

// initMode represents the state of the initialization screen, which decides which buttons are shown to the user.
type initMode uint8

const (
	// modeLoading is the default state while config and cache are still being checked.
	modeLoading initMode = iota

	// modeConfigError means the config failed to load or has an unparseable keymap.
	modeConfigError
)

// Model holds the init view state and data.
type Model struct {
	// logger is the shared log service this view reads from.
	logger *logging.Logger

	// followTail keeps the viewport pinned to the newest logs as new ones arrive.
	followTail bool

	// logAnchor is the sequence number of the oldest visible log when followTail is false.
	logAnchor uint64

	// pendingTopKey arms the scroll-to-top sequence (default is "gg").
	pendingTopKey bool

	// mode decides which buttons are shown to the user depending on the config and cache state.
	mode initMode

	// cursorPosition indexes the buttons visible in the current mode.
	cursorPosition int

	// keymap is used to properly map actions, and render the hint of the supported init actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
