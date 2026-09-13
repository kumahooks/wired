package card

// RowState marks what state a row is rendered in.
type RowState uint8

const (
	RowNormal  RowState = iota // an unfocused, ordinary row.
	RowFocused                 // the row the cursor is on.
)

// Row is one line of the card's inner content.
type Row struct {
	Text   string   // the text being rendered in the row.
	State  RowState // whether the current row is focused or not.
	Indent int      // the number of indent levels the row is padded by.
}

// BottomBorderTextsDirection marks from which corner the bottom border's texts are rendered.
type BottomBorderTextsDirection uint8

const (
	LeftToRight BottomBorderTextsDirection = iota // texts fill from the left corner toward the right.
	RightToLeft                                   // texts fill from the right corner toward the left.
)
