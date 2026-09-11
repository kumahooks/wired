package library

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the library screen.
type Style struct {
	header          lipgloss.Style // renders the screen title line.
	headerSeparator lipgloss.Style // renders the dot separator between the header and its subtitle.
	headerSubtitle  lipgloss.Style // renders the subtitle next to the screen's title.

	card        lipgloss.Style // the unselected base bordered box the lists wrap their content with.
	cardFocused lipgloss.Style // the selected base bordered box the lists wrap their content with.

	listRow        lipgloss.Style // renders an unselected row of the list.
	listRowFocused lipgloss.Style // renders the row of the list the cursor is at.
	listRemainder  lipgloss.Style // renders the "...and N more" remainder line.

	muted lipgloss.Style // renders the fallback message for tiny windows.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// header is the very first text in the screen, with its subtitle right next to it.
		header:          lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
		headerSeparator: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		headerSubtitle:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep),

		// a card has two states: either the card cursor highlights them, or not.
		card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(resolvedTheme.BorderPanel),
		cardFocused: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(resolvedTheme.AccentDeep),

		// the list rows have two states: either the cursor highlights them, or not.
		listRow:        lipgloss.NewStyle().Foreground(resolvedTheme.TextDim),
		listRowFocused: lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),

		// shows the fallback message when the window cannot fit the layout.
		muted: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted).Italic(true),
	}
}
