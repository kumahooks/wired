package card

import "charm.land/lipgloss/v2"

// Row is one line of the card's inner content.
type Row struct {
	Text   string // the text being rendered in the row, used by single-text rows.
	Key    string // the key the view's cursor resolution locates the row across rebuilds.
	Indent int    // the number of indent levels the row is padded by.

	Columns     []string        // the row's cell texts, one per column. Rendered only if non-empty.
	VisualStyle *lipgloss.Style // the row's own style, replacing the normal row style.
}

// ColumnConstraint bounds one column's cell width and marks whether the width freed by the other columns' caps flows into it.
type ColumnConstraint struct {
	MaxWidth        int  // the column's maximum cell width in display columns, 0 for unbounded.
	AbsorbsOverflow bool // whether the column receives the width freed by other's columns caps.
}

// BottomBorderTextsDirection marks from which corner the bottom border's texts are rendered.
type BottomBorderTextsDirection uint8

const (
	LeftToRight BottomBorderTextsDirection = iota // texts fill from the left corner toward the right.
	RightToLeft                                   // texts fill from the right corner toward the left.
)
