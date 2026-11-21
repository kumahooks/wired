package albumcard

import "wired/internal/app/components/box"

// Cover layout constants for the album card.
const (
	coverColumns     = 12 // the fixed cover image width.
	coverRows        = 8  // the fixed cover image height.
	coverGutterWidth = 2  // the blank columns between the cover image and the track table.
)

// Track table column layout constants for the album card.
const (
	indexColumnWidth        = 3  // the width of the track index column.
	lengthColumnWidth       = 7  // the width of the track length column.
	columnGapWidth          = 2  // the blank columns between two track cells.
	minimumTitleColumnWidth = 20 // the smallest width the title column renders at beside the other columns.

	// minimumTrackColumnWidth is the smallest width the track table renders its column.
	minimumTrackColumnWidth = indexColumnWidth + columnGapWidth + minimumTitleColumnWidth +
		columnGapWidth + lengthColumnWidth
)

// MinimumWidth is the smallest width the album card renders its full track table at.
const MinimumWidth = box.BorderWidth + minimumTrackColumnWidth

// Track table header labels, in render order.
const (
	indexColumnHeader  = "#"     // the track position column header.
	titleColumnHeader  = "title" // the track title column header.
	lengthColumnHeader = "len"   // the track length column header.
)
