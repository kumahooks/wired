package musicbrainz

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the lipgloss styles for the MusicBrainz view.
type Style struct {
	frame           lipgloss.Style // the bordered overlay card the whole view renders within.
	header          lipgloss.Style // renders the screen title.
	headerSeparator lipgloss.Style // renders the dot separator between the title and the subtitle.
	headerSubtitle  lipgloss.Style // renders the screen subtitle.

	card      lipgloss.Style // the base bordered box every card wraps its content with.
	cardTitle lipgloss.Style // renders the title written into the card's first line.

	rowLabel        lipgloss.Style // renders a tag row's label.
	rowLabelFocused lipgloss.Style // renders the label of the focused diff field.
	muted           lipgloss.Style // renders the tiny window fallback message and loading text.

	diffRemoved      lipgloss.Style // renders a removed value line in the MusicBrainz diff.
	diffAdded        lipgloss.Style // renders an added value line in the MusicBrainz diff.
	diffAddedFocused lipgloss.Style // renders the focused added value line in the MusicBrainz diff.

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

		// card wraps every changed field panel in a rounded border.
		card:      lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(resolvedTheme.BorderPanel),
		cardTitle: lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractive).Bold(true),

		// rowLabel and rowLabelFocused render the labels of the diff rows.
		rowLabel:        lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),
		rowLabelFocused: lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractive).Bold(true),

		// muted renders the fallback message and the loading status line.
		muted: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),

		// diffRemoved, diffAdded, and diffAddedFocused render the diff value lines.
		diffRemoved:      lipgloss.NewStyle().Foreground(resolvedTheme.AccentError),
		diffAdded:        lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractive).Bold(true),
		diffAddedFocused: lipgloss.NewStyle().Foreground(resolvedTheme.AccentBright).Bold(true),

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
