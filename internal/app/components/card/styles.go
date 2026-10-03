package card

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// rowState marks whether a rendered row is the cursor's row.
type rowState uint8

const (
	rowStateNormal  rowState = iota // an unfocused, ordinary row.
	rowStateFocused                 // the row the cursor is on.
)

// Style holds the component-specific lipgloss styles for the selectable list card.
type Style struct {
	card        lipgloss.Style // the unselected bordered box the card wraps its content with.
	cardFocused lipgloss.Style // the selected bordered box the card wraps its content with.

	columnHeader lipgloss.Style // renders the column header line above the rows.
	rowNormal    lipgloss.Style // renders an unfocused, ordinary row.
	rowFocused   lipgloss.Style // renders the row the cursor is on.

	emptyText lipgloss.Style // renders the muted hint shown when the card holds no rows.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// a card has two states: either the card cursor highlights them, or not.
		card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(resolvedTheme.BorderPanel),
		cardFocused: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(resolvedTheme.AccentDeep),

		// the header line naming each column, rendered above the rows.
		columnHeader: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		// the rows have two states: either the cursor highlights them, or not.
		rowNormal: lipgloss.NewStyle().Foreground(resolvedTheme.TextDim),
		rowFocused: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentInteractive).
			Bold(true),

		// the hint a card shows when it holds no rows.
		emptyText: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted).Italic(true),
	}
}

// row renders a row line in the style of its current state. A row carrying its own visual style replaces the normal row style.
func (style Style) row(state rowState, visualStyle *lipgloss.Style) lipgloss.Style {
	if state == rowStateFocused {
		return style.rowFocused
	}

	if visualStyle != nil {
		return *visualStyle
	}

	return style.rowNormal
}
