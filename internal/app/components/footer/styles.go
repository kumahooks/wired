package footer

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

type Style struct {
	mode           lipgloss.Style // the left corner text.
	appName        lipgloss.Style // the right corner item.
	middle         lipgloss.Style // the filler between both items.
	separatorLeft  lipgloss.Style // the left cell of the separator.
	separatorRight lipgloss.Style // the right cell of the separator.
}

func newStyle(resolvedTheme theme.Theme) Style {
	style := Style{
		mode: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentInteractive).
			Padding(0, itemHorizontalPadding),

		appName: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentDeep).
			Padding(0, itemHorizontalPadding),

		middle: lipgloss.NewStyle().
			Background(resolvedTheme.SurfaceAlt),

		separatorLeft: lipgloss.NewStyle().
			Foreground(resolvedTheme.AccentInteractive).
			Background(resolvedTheme.Surface),

		separatorRight: lipgloss.NewStyle().
			Foreground(resolvedTheme.SurfaceAlt).
			Background(resolvedTheme.Surface),
	}

	return style
}
