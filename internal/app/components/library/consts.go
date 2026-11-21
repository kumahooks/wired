package library

import (
	"wired/internal/app/components/albumcard"
	"wired/internal/app/components/box"
	"wired/internal/app/components/card"
)

// Main card column header labels.
const (
	artistColumnHeader = "artist"
	albumsColumnHeader = "albums"
	tracksColumnHeader = "tracks"
	albumColumnHeader  = "album"
)

// Layout constants for the library view.
const (
	screenPaddingHeight = 1 // the blank rows kept above and below the screen content.
	screenPaddingWidth  = 2 // the blank columns kept at the left and right of the screen content.
	headerHeight        = 1 // the header's fixed height.

	mainCardWidthPercent   = 40                         // the available width the main card takes.
	secondCardWidthPercent = 100 - mainCardWidthPercent // the album card's share of the available width.

	// minimumNameColumnWidth is the smallest cell width the main card's artist/album name column renders at.
	minimumNameColumnWidth = 12
	// mainCardCountColumnWidth caps the count columns at their longest header width.
	mainCardCountColumnWidth = max(len(albumsColumnHeader), len(tracksColumnHeader))
	// minimumMainCardWidth is the smallest width the main card renders its full table at.
	minimumMainCardWidth = box.BorderWidth + minimumNameColumnWidth + mainCardCountColumnWidth*2 + card.ColumnCellGapWidth*2

	// minimumMainCardWidthShare and minimumAlbumCardWidthShare are the available widths each card needs under the 40/60 split.
	minimumMainCardWidthShare  = (minimumMainCardWidth*100 + mainCardWidthPercent - 1) / mainCardWidthPercent
	minimumAlbumCardWidthShare = (albumcard.MinimumWidth*100 + secondCardWidthPercent - 1) /
		secondCardWidthPercent

	// minWindowWidth is the smallest width the screen renders its full layout at.
	minWindowWidth = screenPaddingWidth*2 + max(minimumMainCardWidthShare, minimumAlbumCardWidthShare)
	// minWindowHeight is the smallest height the screen renders its full layout at.
	minWindowHeight = screenPaddingHeight*2 + headerHeight + 2 + 2
)

// Main card column definitions, in render order.
var (
	// artistModeColumns defines the main card's columns in artist mode.
	artistModeColumns = []mainCardColumn{
		{header: artistColumnHeader, widthPercent: 2, absorbsOverflow: true},
		{header: albumsColumnHeader, widthPercent: 1, maxWidth: mainCardCountColumnWidth},
		{header: tracksColumnHeader, widthPercent: 1, maxWidth: mainCardCountColumnWidth},
	}

	// albumModeColumns defines the main card's columns in album mode.
	albumModeColumns = []mainCardColumn{
		{header: albumColumnHeader, widthPercent: 1, absorbsOverflow: true},
		{header: tracksColumnHeader, widthPercent: 1, maxWidth: mainCardCountColumnWidth},
	}
)

// Decorative constants for the library view.
const (
	headerTitle     = "library"            // the screen's title line.
	headerSeparator = " · "                // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "are you feel good?" // the subtitle next to the header title.

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the library."
)
