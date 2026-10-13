package progressbar

// Layout constants for the progress bar.
const (
	height            = 1 // the number of window lines the progress bar takes.
	horizontalPadding = 2 // the space between the window edges and the bar's items.
	itemGap           = 1 // the space between a time text and the bar.
)

// Rendered bar glyphs.
const (
	barFillGlyph  = "━" // the filled cell of the bar.
	barHeadGlyph  = "●" // the playhead cell sitting on the bar's edge.
	barEmptyGlyph = "─" // the empty cell of the bar.
)

// unknownDurationText is shown in the total time when the track's length is unknown.
const unknownDurationText = "--:--"
