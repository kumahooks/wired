package metatags

import (
	"charm.land/bubbles/v2/textinput"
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

	rowLabel        lipgloss.Style // renders a tag row's label.
	rowLabelFocused lipgloss.Style // renders the label of the field the focus ring is at.
	rowValue        lipgloss.Style // renders a tag row's value.
	empty           lipgloss.Style // renders the placeholder dashes for empty values.
	muted           lipgloss.Style // renders the small-window fallback message.

	textInput textinput.Styles // the styles of the edit inputs.

	buttonFocused lipgloss.Style // renders the button the cursor is at.
	buttonBlurred lipgloss.Style // renders the button the cursor is NOT at.
}

// newTextInputStyle builds the edit input styles from the theme.
func newTextInputStyle(resolvedTheme theme.Theme) textinput.Styles {
	styles := textinput.DefaultDarkStyles()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(resolvedTheme.AccentBright).Bold(true)
	styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint)
	styles.Blurred.Text = lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted)
	styles.Blurred.Placeholder = lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint)
	styles.Cursor.Color = resolvedTheme.AccentInteractive

	return styles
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
		rowLabel:        lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),
		rowLabelFocused: lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractive).Bold(true),
		rowValue:        lipgloss.NewStyle().Foreground(resolvedTheme.AccentBright).Bold(true),

		// empty renders the dashed placeholder for missing tags.
		empty: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),

		// muted renders the small-window fallback message.
		muted: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),

		// textInput renders the edit inputs in their focused and blurred states.
		textInput: newTextInputStyle(resolvedTheme),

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
