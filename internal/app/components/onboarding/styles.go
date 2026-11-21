package onboarding

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/theme"
)

// Style holds the component-specific lipgloss styles for the onboarding card.
type Style struct {
	frame           lipgloss.Style // the bordered overlay card the whole view renders within.
	header          lipgloss.Style // renders the card's title.
	headerSeparator lipgloss.Style // renders the dot separator between a title and its subtitle.
	headerSubtitle  lipgloss.Style // renders the card's subtitle.

	sectionTitle    lipgloss.Style // renders the current page's title.
	sectionSubtitle lipgloss.Style // renders the current page's subtitle.

	text   lipgloss.Style // renders the card's body copy.
	key    lipgloss.Style // renders a keycap inside the body.
	accent lipgloss.Style // renders emphasized body.
	muted  lipgloss.Style // renders the truncation marker.

	hint      lipgloss.Style // renders the hint line's words.
	pageCount lipgloss.Style // renders the current page and the total page count.

	button lipgloss.Style // renders the single action button.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// frame wraps the header, body, button, and hint in a rounded border.
		frame: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(resolvedTheme.BorderPanel).
			Padding(0, frameHorizontalPadding),

		// header is the first text in the card, with its subtitle right next to it.
		header:          lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
		headerSeparator: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		headerSubtitle:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep),

		// sectionTitle and sectionSubtitle name the topic the current page explains.
		sectionTitle:    lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractiveLight).Bold(true),
		sectionSubtitle: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),

		// text is the card's body copy.
		text: lipgloss.NewStyle().Foreground(resolvedTheme.TextPrimary),

		// keys reuse the color the whichkey card gives them.
		key:    lipgloss.NewStyle().Foreground(resolvedTheme.AccentPrompt).Bold(true),
		accent: lipgloss.NewStyle().Foreground(resolvedTheme.AccentInteractiveLight),
		muted:  lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted),

		// hint and pageCount annotate the card's last line.
		hint:      lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		pageCount: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),

		// the card holds a single button, always focused.
		button: lipgloss.NewStyle().
			Foreground(resolvedTheme.Surface).
			Background(resolvedTheme.AccentInteractive).
			Bold(true).
			Padding(0, 2),
	}
}
