package card

import (
	"charm.land/lipgloss/v2"

	"wired/internal/app/components/box"
)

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

// Model holds the selectable list card's view state.
type Model struct {
	focused            bool   // whether the card is the focused card on screen.
	focusedRow         int    // the highlighted row index.
	alwaysRenderCursor bool   // whether the cursor's row highlight renders while the card is unfocused.
	rows               []Row  // the card's inner content, in render order.
	emptyText          string // the muted hint rendered inside the card when rows is empty.

	columnHeaders        []string           // the header label per column, rendered above the rows.
	columnWidthPercents  []int              // the width of each column, as percents of the card's inner width.
	columnConstraints    []ColumnConstraint // the cap and overflow behavior of each column.
	bottomTexts          []string           // the texts embedded in the bottom border, in render order.
	bottomTextsDirection box.Direction      // which corner the bottom border's texts fill from.
	scrollOffset         int                // the first row index rendered when the rows overflow the card's inner height.

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
