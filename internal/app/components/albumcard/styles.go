package albumcard

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the album card.
type Style struct {
	border        lipgloss.Style // the box border while the card is unfocused.
	borderFocused lipgloss.Style // the box border while the card is focused.

	albumHeader  lipgloss.Style // renders an album's name row.
	columnHeader lipgloss.Style // renders the track table's column header row.
	trackNormal  lipgloss.Style // renders a track title row.
	trackFocused lipgloss.Style // renders the album or track row under the cursor.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// the card renders a border in two states: unfocused, and focus-accented.
		border:        lipgloss.NewStyle().BorderForeground(resolvedTheme.BorderPanel),
		borderFocused: lipgloss.NewStyle().BorderForeground(resolvedTheme.AccentDeep),

		// the album name row is a bold accent over the track rows.
		albumHeader: lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractive).Bold(true),
		// the header line naming each track column, rendered above the track rows.
		columnHeader: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		trackNormal:  lipgloss.NewStyle().Foreground(resolvedTheme.TextDim),

		// the cursor's row is an inverted color block.
		trackFocused: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentInteractive).
			Bold(true),
	}
}
