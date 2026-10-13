package progressbar

import (
	"fmt"
	"time"
)

// Layout constants for the progress bar.
const (
	height            = 1 // the number of window lines the progress bar takes.
	horizontalPadding = 2 // the space between the window edges and the bar's items.
	itemGap           = 1 // the space between a time text and the bar.
)

// Rendered bar glyphs.
const (
	barFillGlyph  = "━" // the filled cell of the bar.
	barHeadGlyph  = "●" // the playhead cell sitting on the bar's edge.
	barEmptyGlyph = "─" // the empty cell of the bar.
)

// unknownDurationText is shown in the total time when the track's length is unknown.
const unknownDurationText = "--:--"

// formatPlaybackTime renders a duration either as mm:ss or h:mm:ss.
func formatPlaybackTime(duration time.Duration) string {
	if duration <= 0 {
		return "00:00"
	}

	totalSeconds := int(duration.Seconds())
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	seconds := totalSeconds % 60

	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}

	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}
