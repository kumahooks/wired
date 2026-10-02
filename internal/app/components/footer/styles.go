package footer

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

type Style struct {
	mode    lipgloss.Style // the left corner text.
	track   lipgloss.Style // the title of the track currently being played.
	volume  lipgloss.Style // the playback volume text.
	appName lipgloss.Style // the right corner text.

	separatorLeft  lipgloss.Style // the left cell of the separator.
	separatorRight lipgloss.Style // the right cell of the separator.

	rightSeparatorLeft  lipgloss.Style // the left cell of the volume to app name separator.
	rightSeparatorRight lipgloss.Style // the right cell of the volume to app name separator.
}

func newStyle(resolvedTheme theme.Theme) Style {
	style := Style{
		mode: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentInteractive).
			Padding(0, itemHorizontalPadding),

		track: lipgloss.NewStyle().
			Background(resolvedTheme.SurfaceAlt),

		volume: lipgloss.NewStyle().
			Foreground(resolvedTheme.TextPrimary).
			Background(resolvedTheme.SurfaceAlt).
			Padding(0, itemHorizontalPadding),

		appName: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentDeep).
			Padding(0, itemHorizontalPadding),

		separatorLeft: lipgloss.NewStyle().
			Foreground(resolvedTheme.AccentInteractive).
			Background(resolvedTheme.Surface),

		separatorRight: lipgloss.NewStyle().
			Foreground(resolvedTheme.SurfaceAlt).
			Background(resolvedTheme.Surface),

		rightSeparatorLeft: lipgloss.NewStyle().
			Foreground(resolvedTheme.SurfaceAlt).
			Background(resolvedTheme.Surface),

		rightSeparatorRight: lipgloss.NewStyle().
			Foreground(resolvedTheme.AccentDeep).
			Background(resolvedTheme.Surface),
	}

	return style
}
