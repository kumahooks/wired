package box

// Layout constants for the box view.
const (
	BorderWidth  = 2 // the horizontal space a box's left and right borders consume.
	BorderHeight = 2 // the vertical space a box's top and bottom borders consume.

	bottomBorderMinLeftSize  = 1 // the minimum border characters kept to the left of any bottom text.
	bottomBorderMinRightSize = 1 // the minimum border characters kept to the right of any bottom text.
	bottomBorderEdgesWidth   = 2 // the length of the edges around a rendered bottom border text.

	bottomBorderCharacter = "─" // the character rendered on the bottom border itself.
	bottomBorderLeftEdge  = "┤" // the tee junction rendered left of the bottom border text.
	bottomBorderRightEdge = "├" // the tee junction rendered right of the bottom border text.

)
