package progressbar

import "time"

type Model struct {
	elapsed time.Duration // how far the loaded track is, zero when nothing is loaded.
	total   time.Duration // the loaded track's length, zero when unknown.

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
