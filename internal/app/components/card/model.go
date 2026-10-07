// Package card implements a selectable list card, which is a bordered box listing selectable rows, with optional texts
// rendered within the bottom border.
package card

import (
	"fmt"

	"wired/internal/core/theme"
)

// Model holds the selectable list card's view state.
type Model struct {
	focused            bool   // whether the card is the focused card on screen.
	focusedRow         int    // the highlighted row index.
	alwaysRenderCursor bool   // whether the cursor's row highlight renders while the card is unfocused.
	rows               []Row  // the card's inner content, in render order.
	emptyText          string // the muted hint rendered inside the card when rows is empty.

	columnHeaders        []string                   // the header label per column, rendered above the rows.
	columnWidthPercents  []int                      // the width of each column, as percents of the card's inner width.
	columnConstraints    []ColumnConstraint         // the cap and overflow behavior of each column.
	bottomTexts          []string                   // the texts embedded in the bottom border, in render order.
	bottomTextsDirection BottomBorderTextsDirection // which corner the bottom border's texts fill from.
	scrollOffset         int                        // the first row index rendered when the rows overflow the card's inner height.

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}

// New returns an empty card model with a default theme.
func New() *Model {
	return &Model{
		style: newStyle(theme.Default()),
	}
}

// SetBottomTexts stores the texts rendered within the bottom border.
func (model *Model) SetBottomTexts(texts []string, direction BottomBorderTextsDirection) {
	model.bottomTexts = append([]string(nil), texts...)
	model.bottomTextsDirection = direction
}

// SetRows stores the card's inner content, in render order.
func (model *Model) SetRows(rows []Row) {
	model.rows = append([]Row(nil), rows...)
	for rowIndex, row := range model.rows {
		if row.VisualStyle != nil {
			styleCopy := *row.VisualStyle
			model.rows[rowIndex].VisualStyle = &styleCopy
		}

		model.rows[rowIndex].Columns = append([]string(nil), row.Columns...)
	}
}

// SetEmptyText stores the muted hint rendered inside the card when it holds no rows.
func (model *Model) SetEmptyText(text string) {
	model.emptyText = text
}

// SetColumnHeaders stores the header label rendered per column, above the rows.
func (model *Model) SetColumnHeaders(headers []string) {
	model.columnHeaders = append([]string(nil), headers...)
}

// SetColumnWidths stores each column's width as a relative weight percent to the row's available body width.
func (model *Model) SetColumnWidths(percents []int) {
	for _, percent := range percents {
		if percent <= 0 {
			panic(fmt.Sprintf("[card:SetColumnWidths] column width percents must be positive, got %d", percent))
		}
	}

	model.columnWidthPercents = append([]int(nil), percents...)
}

// SetColumnConstraints stores each column's cap and overflow behavior.
func (model *Model) SetColumnConstraints(constraints []ColumnConstraint) {
	for _, constraint := range constraints {
		if constraint.MaxWidth < 0 {
			panic(
				fmt.Sprintf(
					"[card:SetColumnConstraints] column max width must be non-negative, got %d",
					constraint.MaxWidth,
				),
			)
		}
	}

	model.columnConstraints = append([]ColumnConstraint(nil), constraints...)
}

// SetFocusedRow stores the highlighted row index.
func (model *Model) SetFocusedRow(index int) {
	model.focusedRow = index
}

// SetFocused stores whether the card is the focused card on screen.
func (model *Model) SetFocused(focused bool) {
	model.focused = focused
}

// SetAlwaysRenderCursor stores whether the cursor's row highlight renders while the card is unfocused.
func (model *Model) SetAlwaysRenderCursor(alwaysRenderCursor bool) {
	model.alwaysRenderCursor = alwaysRenderCursor
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}
