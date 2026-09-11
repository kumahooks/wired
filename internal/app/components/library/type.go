package library

import (
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
)

// Model holds the library browser view state and data.
type Model struct {
	// points at the orchestrator's owned library.
	library *audio.Library

	cursorPositionHorizontally int // current positiion of the cursor horizontally (what list).
	cursorPositionVertically   int // current position of the cursor vertically (what row in the current list).

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
