package logs

import (
	"charm.land/lipgloss/v2"

	"wired/internal/core/logging"
	"wired/internal/core/theme"
)

type Style struct {
	header          lipgloss.Style // renders the screen title line.
	headerSeparator lipgloss.Style // renders the dot separator between the header and its subtitle.
	headerSubtitle  lipgloss.Style // renders the subtitle next to the screen's title.

	muted lipgloss.Style // renders the fallback message for tiny windows.

	logInfo    lipgloss.Style // renders an info log row.
	logDebug   lipgloss.Style // renders a debug log row.
	logWarning lipgloss.Style // renders a warning log row.
}

func newStyle(resolvedTheme theme.Theme) Style {
	return Style{
		// header is the very first text in the screen, with its subtitle right next to it.
		header:          lipgloss.NewStyle().Foreground(resolvedTheme.TextStrong).Bold(true),
		headerSeparator: lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		headerSubtitle:  lipgloss.NewStyle().Foreground(resolvedTheme.AccentDeep),

		// shows the fallback message when the window cannot fit the layout.
		muted: lipgloss.NewStyle().Foreground(resolvedTheme.TextMuted).Italic(true),

		// the log rows use different foreground colors so the user can tell levels apart.
		logInfo:    lipgloss.NewStyle().Foreground(resolvedTheme.TextPrimary),
		logDebug:   lipgloss.NewStyle().Foreground(resolvedTheme.TextFaint),
		logWarning: lipgloss.NewStyle().Foreground(resolvedTheme.AccentError),
	}
}

// logRowStyle returns the row style for a log level.
func (style Style) logRowStyle(level logging.Level) *lipgloss.Style {
	var rowStyle lipgloss.Style

	switch level {
	case logging.LevelDebug:
		rowStyle = style.logDebug
	case logging.LevelWarning:
		rowStyle = style.logWarning
	default:
		rowStyle = style.logInfo
	}

	return &rowStyle
}
