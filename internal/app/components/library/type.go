package library

import (
	"wired/internal/app/components/card"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
)

// artistAlbumState maps whether the renderer shows a list of artists or of albums.
type artistAlbumState int

const (
	artistList artistAlbumState = iota
	albumList
)

// listCard holds the state of one card in the library view's card grid.
type listCard struct {
	card   *card.Model // the rendered card box.
	cursor int         // the focused row index within the card's logical rows.

	expanded  map[string]bool // expanded tracks which album keys render their files inline in artist mode.
	albumKeys []string        // albumKeys holds the album keys aligned with the card's logical rows.
}

// Model holds the library browser view state and data.
type Model struct {
	// points at the orchestrator's owned library.
	library *audio.Library

	mode        artistAlbumState // mode is the main card's artist/album list mode.
	cards       []listCard       // index 0 is the main card, index 1 the mode's second card.
	focusedCard int              // which card is focused.

	artistRowNames []string // sorted artist row names for the artist mode view.
	albumRowNames  []string // sorted album row names for the album mode view.

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
