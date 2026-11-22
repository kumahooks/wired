package library

import (
	"wired/internal/app/components/albumcard"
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

// mainCardColumn is one column of the main card's table.
type mainCardColumn struct {
	header          string // the column's header label.
	widthPercent    int    // the column's width weight percent.
	maxWidth        int    // the column's maximum cell width with 0 meaning unbounded.
	absorbsOverflow bool   // whether the column receives width freed by the other columns' caps.
}

// listCard holds the main card's state.
type listCard struct {
	card      *card.Model // the rendered card box.
	rows      []card.Row  // rows is the card's logical row list, the source of truth for navigation.
	cursor    int         // cursor is the focused row index within rows, -1 for no selection.
	cursorKey string      // cursorKey is the key of the row under the cursor.
}

// Model holds the library browser view state and data.
type Model struct {
	// catalog is the read-only, pre-sorted browse snapshot the view renders from
	catalog *audio.Catalog

	// albumByKey indexes the catalog's albums for faster lookup.
	albumByKey map[string]*audio.AlbumEntry

	mode        artistAlbumState // mode is the main card's artist/album list mode.
	mainCard    *listCard        // mainCard is the left card, listing artists or albums.
	albumCard   *albumcard.Model // albumCard is the right card, listing the selected artist's albums or album's tracks.
	focusedCard int              // which card is focused.

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
