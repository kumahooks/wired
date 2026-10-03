package playlist

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

type Style struct {
	header          lipgloss.Style // renders the screen title line.
	headerSeparator lipgloss.Style // renders the dot separator between the header and its subtitle.
	headerSubtitle  lipgloss.Style // renders the subtitle next to the screen's title.

	muted           lipgloss.Style // renders the fallback message for tiny windows.
	playingTrackRow lipgloss.Style // renders the cells of the currently playing track's row.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// header is the very first text in the screen, with its subtitle right next to it.
		header:          lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
		headerSeparator: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		headerSubtitle:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep),

		// shows the fallback message when the window cannot fit the layout.
		muted: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted).Italic(true),

		// marks the queue row of the currently playing track.
		playingTrackRow: lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep).Bold(true),
	}
}
