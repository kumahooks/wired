package library

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the library screen.
type Style struct {
	header lipgloss.Style // header renders the "library" title line.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// header currently renders a short text telling the user what is this component goal.
		header: lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
	}
}
