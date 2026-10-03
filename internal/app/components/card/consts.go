package card

// Layout constants for the selectable list card.
const (
	borderWidth  = 2 // the horizontal space the card's left+right border consumes.
	borderHeight = 2 // the vertical space the card's top+bottom border consumes.

	bottomBorderMinLeftSize  = 1 // the minimum amount of border characters to the left of any bottom text.
	bottomBorderMinRightSize = 1 // the minimum amount of border characters to the right of any bottom text.
	bottomBorderEdgesWidth   = 2 // the length of the edges around a rendered bottom border text.

	rowIndentWidth = 2 // the columns of gutter each indent level pads a row's text by.

	columnHeaderCellGap = 2    // the spacing rendered between two column cells.
	columnCellGap       = "  " // the gap string rendered between two column cells.
)

// Decorative constants for the selectable list card.
const (
	bottomBorderCharacter = "─" // the character rendered on the bottom border itself.
	bottomBorderLeftEdge  = "┤" // the tee junction rendered left of the bottom border text.
	bottomBorderRightEdge = "├" // the tee junction rendered right of the bottom border text.
)
