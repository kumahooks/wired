package logging

import (
	"fmt"
	"strings"
)

// FormatLine renders a log with its timestamp, level, origin, and message, flattening embedded line breaks.
func FormatLine(log Log) string {
	message := strings.ReplaceAll(log.Message, "\r\n", " ")
	message = strings.ReplaceAll(message, "\n", " ")
	message = strings.ReplaceAll(message, "\r", " ")

	timestamp := log.Timestamp.Format("02/01 15:04:05.000")
	label := formatLevel(log.Level)
	if log.Origin == "" {
		return fmt.Sprintf("(%s) [%s] %s", timestamp, label, message)
	}

	return fmt.Sprintf("(%s) [%s - %s] %s", timestamp, label, log.Origin, message)
}

// formatLevel returns the display label for a log level.
func formatLevel(level Level) string {
	switch level {
	case LevelDebug:
		return "Debug"
	case LevelWarning:
		return "Warning"
	default:
		return "Info"
	}
}
