// Package footer implements the footer bar.
package footer

import (
	"fmt"

	"wired/internal/core/theme"
)

// New returns a Model idle and unconfigured, with the default app name.
func New() *Model {
	model := &Model{
		mode:        ModeIdle,
		trackText:   "",
		appNameText: "",
		nerdFont:    true,
		style:       newStyle(theme.Default()),
	}
	model.SetVolume(100)

	return model
}

// SetNerdFont selects the Nerd Font volume icons when enabled and the ASCII fallback otherwise.
func (model *Model) SetNerdFont(enabled bool) {
	model.nerdFont = enabled
	model.SetVolume(model.volumePercent)
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

// SetMode sets the bar's playback mode text.
func (model *Model) SetMode(mode Mode) {
	model.mode = mode
}

// SetTrackTitle sets the bar's middle text to the playing track's title.
func (model *Model) SetTrackTitle(trackTitle string) {
	model.trackText = trackTitle
}

// SetAppName sets the bar's app name.
func (model *Model) SetAppName(appName string) {
	model.appNameText = appName
}

// SetVolume sets the bar's volume text to the volume's icon plus a space and the percentage.
func (model *Model) SetVolume(percent int) {
	model.volumePercent = percent
	model.volumeText = fmt.Sprintf("%s %3d%%", formatVolumeIcon(percent, model.nerdFont), percent)
}

// Height is the bar's height.
func (model *Model) Height() int {
	return height
}
