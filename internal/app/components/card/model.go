// Package card implements a selectable list card, which is a bordered box listing selectable rows, with optional texts
// rendered within the bottom border.
package card

import (
	"fmt"

	"wired/internal/app/components/box"
	"wired/internal/core/theme"
)

// New returns an empty card model with a default theme.
func New() *Model {
	return &Model{
		style: newStyle(theme.Default()),
	}
}

// SetBottomTexts stores the texts rendered within the bottom border.
func (model *Model) SetBottomTexts(texts []string, direction box.Direction) {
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
