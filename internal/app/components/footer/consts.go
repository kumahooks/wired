package footer

// Layout constants for the footer bar.
const (
	height                = 1 // the number of window lines the footer bar takes.
	itemHorizontalPadding = 1 // the padding around each item's text.
	horizontalPadding     = 2 // the space between the window edges and the bar's items.

	separatorLeft  = "◤" // the left cell of the separator rune pair.
	separatorRight = "◢" // the right cell of the separator rune pair.

	volumeIconHigh  = "" // the volume icon at 55 percent and above.
	volumeIconLow   = "" // the volume icon at 50 percent and below.
	volumeIconMuted = "" // the volume icon at 0.
)

// volumeIcon returns the icon for a 0 to 100 percent volume level.
func volumeIcon(percent int) string {
	switch {
	case percent <= 0:
		return volumeIconMuted
	case percent <= 50:
		return volumeIconLow
	default:
		return volumeIconHigh
	}
}
