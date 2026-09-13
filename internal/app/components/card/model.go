// Package card implements a selectable list card, which is a bordered box listing selectable rows, with optional texts
// rendered within the bottom border.
package card

import (
	"wired/internal/core/theme"
)

// Model holds the selectable list card's view state.
type Model struct {
	focused              bool                       // whether the card is the focused card on screen.
	focusedRow           int                        // the highlighted row index.
	rows                 []Row                      // the card's inner content, in render order.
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
}

// Rows returns a copy of the card's inner content, in render order.
func (model *Model) Rows() []Row {
	return append([]Row(nil), model.rows...)
}

// SetFocusedRow stores the highlighted row index.
func (model *Model) SetFocusedRow(index int) {
	model.focusedRow = index
}

// SetFocused stores whether the card is the focused card on screen.
func (model *Model) SetFocused(focused bool) {
	model.focused = focused
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}
