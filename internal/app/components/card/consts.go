package card

// Layout constants for the selectable list card.
const (
	borderWidth = 2 // the horizontal space the card's left+right border consumes.
	borderRows  = 2 // the vertical space the card's top+bottom border consumes.

	bottomBorderMinSize    = 2 // the minimum amount of border characters that must be rendered in the bottom border.
	bottomBorderEdgesWidth = 2 // the length of the edges around a rendered bottom border text.
)

// Decorative constants for the selectable list card.
const (
	bottomBorderCharacter = "─" // the character rendered on the bottom border itself.
	bottomBorderLeftEdge  = "┤" // the tee junction rendered left of the bottom border text.
	bottomBorderRightEdge = "├" // the tee junction rendered right of the bottom border text.
)
