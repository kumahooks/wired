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

// Model holds the library browser view state and data.
type Model struct {
	// points at the orchestrator's owned library.
	library *audio.Library

	artistAlbumCard *card.Model // the artist/album card.

	artistAlbumMode               artistAlbumState // whether the artist/album card is in "artist" or "album" list mode.
	cardCursorPosition            int              // what card is currently focused.
	artistAlbumCardCursorPosition int              // the focused row inside the artist/album card.

	artistRowNames []string // sorted artist row names for the artist mode view.
	albumRowNames  []string // sorted album row names for the album mode view.

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
