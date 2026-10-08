package lastfm

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the last.fm screen.
type Style struct {
	frame           lipgloss.Style // the bordered overlay card the whole view renders within.
	header          lipgloss.Style // renders the screen title line.
	headerSeparator lipgloss.Style // renders the dot separator between the header and its subtitle.
	headerSubtitle  lipgloss.Style // renders the subtitle next to the screen's title.

	card     lipgloss.Style // the base bordered box the account card wraps its content with.
	rowLabel lipgloss.Style // renders the label of a "label value" row.
	rowValue lipgloss.Style // renders the value of a "label value" row.
	empty    lipgloss.Style // renders the placeholder dashes for empty values.
	muted    lipgloss.Style // renders secondary text as hints and annotations.

	buttonFocused lipgloss.Style // renders the button the cursor is at.
	buttonBlurred lipgloss.Style // renders the button the cursor is NOT at.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// frame wraps the whole overlay in a rounded border.
		frame: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(resolvedTheme.BorderPanel).
			Padding(0, frameHorizontalPadding),

		// header is the very first text in the screen, with its subtitle right next to it.
		header:          lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
		headerSeparator: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		headerSubtitle:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep),

		// card wraps the account panel in a rounded border.
		card: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(resolvedTheme.BorderPanel),

		// rowLabel and rowValue render the "{label} {value}" pair of the account card.
		rowLabel: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),
		rowValue: lipgloss.NewStyle().Foreground(resolvedTheme.AccentBright).Bold(true),

		// empty renders as dashes for values that are either empty or nil.
		empty: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),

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
