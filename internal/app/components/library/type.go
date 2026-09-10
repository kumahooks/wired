package library

import (
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
)

type Model struct {
	// points at the orchestrator's owned library.
	library *audio.Library

	// keymap is used to properly map actions, and render the hint of the supported init actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
