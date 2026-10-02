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

// enqueueKind names what the library's selection under the cursor resolves to.
type enqueueKind int

const (
	EnqueueArtist enqueueKind = iota
	EnqueueAlbum
	EnqueueTrack
)

// EnqueueTarget is the resolved selection under the library's cursor.
type EnqueueTarget struct {
	Kind  enqueueKind // what kind of enqueue is it.
	Value string      // an artist key, an album key, or a file path, based on Kind.
}

// listCard holds the state of one card in the library view's card grid.
type listCard struct {
	card      *card.Model     // the rendered card box.
	rows      []card.Row      // rows is the card's logical row list, the source of truth for navigation.
	cursor    int             // cursor is the focused row index within rows, -1 for no selection.
	cursorKey string          // cursorKey is the key of the row under the cursor.
	expanded  map[string]bool // expanded tracks which album keys render their files inline in artist mode.
}

// Model holds the library browser view state and data.
type Model struct {
	// catalog is the read-only, pre-sorted browse snapshot the view renders from
	catalog *audio.Catalog

	mode        artistAlbumState // mode is the main card's artist/album list mode.
	cards       []listCard       // index 0 is the main card, index 1 the mode's second card.
	focusedCard int              // which card is focused.

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
