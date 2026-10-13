package progressbar

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

type Style struct {
	elapsed  lipgloss.Style // the elapsed time text.
	total    lipgloss.Style // the total duration text.
	barFill  lipgloss.Style // the played portion of the bar.
	barHead  lipgloss.Style // the playhead on the bar's edge.
	barEmpty lipgloss.Style // the unplayed remainder of the bar.
}

func newStyle(resolvedTheme theme.Theme) Style {
	style := Style{
		elapsed:  lipgloss.NewStyle().Foreground(resolvedTheme.TextDim),
		total:    lipgloss.NewStyle().Foreground(resolvedTheme.TextDim),
		barFill:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractive),
		barHead:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentBright),
		barEmpty: lipgloss.NewStyle().Foreground(resolvedTheme.Track),
	}

	return style
}
