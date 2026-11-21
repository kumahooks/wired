package albumcard

// Track is one track within an album section.
type Track struct {
	Title  string // the track's display title.
	Path   string // the track's file path.
	Length int    // the track's length in seconds.
}

// Section is one album block, with an optional header row followed by its track rows.
type Section struct {
	Header   string  // the album's display name.
	AlbumKey string  // the album's key identity.
	Tracks   []Track // the album's tracks, in render order.
}

// Selection is the album card's resolved cursor.
type Selection struct {
	IsAlbum   bool   // whether the cursor is on an album header row.
	AlbumKey  string // the owning album's key, set for both album and track selections.
	TrackPath string // the selected track's (if any) file path.
}

// row is one selectable line of the album card, the navigation source of truth.
type row struct {
	key      string // the album key on a header row or the track path on a track row.
	albumKey string // the owning album's key.
	isHeader bool   // whether the row is an album header.
}

// coverImageTransmitKey identifies a transmitted cover image bitmap.
type coverImageTransmitKey struct {
	imageID         int // the stable kitty image id the bitmap is transmitted under.
	cellPixelWidth  int // the terminal cell width in pixels the bitmap was fitted to.
	cellPixelHeight int // the terminal cell height in pixels the bitmap was fitted to.
}

// Model holds the album card's view state.
type Model struct {
	sections  []Section // the album blocks the card renders, in render order.
	rows      []row     // rows is the selectable line list derived from sections.
	cursor    int       // cursor is the focused row index within rows. -1 for no selection.
	cursorKey string    // cursorKey is the key of the row under the cursor.

	focused     bool   // whether the card is the focused card on screen.
	scroll      int    // the first display line rendered when the album list overflows.
	bottomLabel string // the text rendered in the bottom border.

	// viewport is the card's total render size the scroll resolves against, 0 until SetViewport is called.
	viewportWidth  int // the card's total width in terminal cells, border included.
	viewportHeight int // the card's total height in terminal cells, border included.

	// cover is the kitty-graphics album cover rendered beside each album block.
	coverSupported   bool                  // whether the terminal supports the kitty cover protocol.
	coverTransmitKey coverImageTransmitKey // the last transmitted cover, so an unchanged pair is not retransmitted.
	coverFogged      bool                  // whether a view overlay is fogging the base.

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
