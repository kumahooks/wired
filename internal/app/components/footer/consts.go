package footer

// Layout constants for the footer bar.
const (
	height                = 1 // the number of window lines the footer bar takes.
	itemHorizontalPadding = 1 // the padding around each item's text.
	horizontalPadding     = 2 // the space between the window edges and the bar's items.

	separatorLeft  = "◤" // the left cell of the separator rune pair.
	separatorRight = "◢" // the right cell of the separator rune pair.

	volumeIconHigh       = "" // the volume icon at 55 percent and above.
	volumeIconHighASCII  = "^" // the volume icon at 55 percent and above (ASCII).
	volumeIconLow        = "" // the volume icon at 50 percent and below.
	volumeIconLowASCII   = "v" // the volume icon at 50 percent and below (ASCII).
	volumeIconMuted      = "" // the volume icon at 0.
	volumeIconMutedASCII = "x" // the volume icon at 0 (ASCII).
)
