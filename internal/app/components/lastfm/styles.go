package lastfm

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the last.fm screen.
type Style struct {
	header          lipgloss.Style // renders the screen title line.
	headerSeparator lipgloss.Style // renders the dot separator between the header and its subtitle.
	headerSubtitle  lipgloss.Style // renders the subtitle next to the screen's title.

	muted lipgloss.Style // renders secondary text as hints and annotations.

	buttonFocused lipgloss.Style // renders the button the cursor is at.
	buttonBlurred lipgloss.Style // renders the button the cursor is NOT at.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// header is the very first text in the screen, with its subtitle right next to it.
		header:          lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
		headerSeparator: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		headerSubtitle:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep),

		// muted renders hints and annotations.
		muted: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),

		// the buttons in this component have two states: either the cursor is selecting them, or not.
		buttonFocused: lipgloss.NewStyle().
			Foreground(resolvedTheme.TextStrong).
			Background(resolvedTheme.AccentInteractive).
			Bold(true).
			Padding(0, 2),
		buttonBlurred: lipgloss.NewStyle().
			Foreground(resolvedTheme.TextMuted).
			Background(resolvedTheme.SurfaceAlt).
			Padding(0, 2),
	}
}
