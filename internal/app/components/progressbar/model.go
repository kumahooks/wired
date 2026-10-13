// Package progressbar implements the playback progress bar shown above the footer.
package progressbar

import (
	"time"

	"wired/internal/core/theme"
)

// New returns a Model at zero progress, unconfigured, with the default theme.
func New() *Model {
	return &Model{
		style: newStyle(theme.Default()),
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

// SetProgress sets how far the loaded track is and how long it is.
func (model *Model) SetProgress(elapsed time.Duration, total time.Duration) {
	model.elapsed = elapsed
	model.total = total
}

// Reset drops the progress back to zero.
func (model *Model) Reset() {
	model.elapsed = 0
	model.total = 0
}

// Height is the bar's height.
func (model *Model) Height() int {
	return height
}
