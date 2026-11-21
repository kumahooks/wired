package onboarding

import (
	"wired/internal/core/keymap"
)

// Model holds the onboarding card state.
type Model struct {
	// keyMap is used for page navigation and the button selection.
	keyMap keymap.KeyMap

	// pageIndex is the page currently shown.
	pageIndex int

	// configPath is the resolved path to the user's config file.
	configPath string

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
