package card

// Row is one line of the card's inner content.
type Row struct {
	Text   string // the text being rendered in the row.
	Key    string // the key the view's cursor resolution locates the row across rebuilds.
	Indent int    // the number of indent levels the row is padded by.
}

// BottomBorderTextsDirection marks from which corner the bottom border's texts are rendered.
type BottomBorderTextsDirection uint8

const (
	LeftToRight BottomBorderTextsDirection = iota // texts fill from the left corner toward the right.
	RightToLeft                                   // texts fill from the right corner toward the left.
)
