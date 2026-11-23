package metatags

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the file metatags screen.
type Style struct {
	frame           lipgloss.Style // the bordered overlay card the whole view renders within.
	header          lipgloss.Style // renders the screen title.
	headerSeparator lipgloss.Style // renders the dot separator between the title and the subtitle.
	headerSubtitle  lipgloss.Style // renders the screen subtitle.

	card      lipgloss.Style // the base bordered box every tag card wraps its content with.
	cardTitle lipgloss.Style // renders the title written into the card's first line.

	rowLabel lipgloss.Style // renders a tag row's label.
	rowValue lipgloss.Style // renders a tag row's value.
	empty    lipgloss.Style // renders the placeholder dashes for empty values.
	muted    lipgloss.Style // renders the small-window fallback message.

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

		// header, separator, and subtitle share the title line.
		header:          lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
		headerSeparator: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		headerSubtitle:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep),

		// card wraps every tag panel in a rounded border.
		card: lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(resolvedTheme.BorderPanel),
		// cardTitle renders card names.
		cardTitle: lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractive).Bold(true),

		// rowLabel and rowValue render the "{label} {value}" pair of every tag row.
		rowLabel: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),
		rowValue: lipgloss.NewStyle().Foreground(resolvedTheme.AccentBright).Bold(true),

		// empty renders the dashed placeholder for missing tags.
		empty: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),

		// muted renders the small-window fallback message.
		muted: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),

		// the buttons in this component have two states: either the cursor is selecting them, or not.
		buttonFocused: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentInteractive).
			Bold(true).
			Padding(0, 2),
		buttonBlurred: lipgloss.NewStyle().
			Foreground(resolvedTheme.TextMuted).
			Background(resolvedTheme.SurfaceAlt).
			Padding(0, 2),
	}
}
