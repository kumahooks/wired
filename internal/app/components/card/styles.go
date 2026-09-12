package card

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the selectable list card.
type Style struct {
	card        lipgloss.Style // the unselected bordered box the card wraps its content with.
	cardFocused lipgloss.Style // the selected bordered box the card wraps its content with.

	rowNormal  lipgloss.Style // renders an unfocused, ordinary row.
	rowFocused lipgloss.Style // renders the row the cursor is on.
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

		// the rows have two states: either the cursor highlights them, or not.
		rowNormal: lipgloss.NewStyle().Foreground(resolvedTheme.TextDim),
		rowFocused: lipgloss.NewStyle().
			Foreground(resolvedTheme.TextStrong).
			Background(resolvedTheme.AccentInteractive).
			Bold(true),
	}
}

// row renders a row line in the style of its current state.
func (style Style) row(state RowState) lipgloss.Style {
	if state == RowFocused {
		return style.rowFocused
	}

	return style.rowNormal
}
