// Package footer implements the footer bar.
package footer

import "wired/internal/core/theme"

// New returns a Model idle and unconfigured, with the default app name.
func New() *Model {
	return &Model{
		mode:        ModeIdle,
		middleText:  "",
		appNameText: "",
		style:       newStyle(theme.Default()),
	}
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
	model.middleText = trackTitle
}

// SetAppName sets the bar's app name.
func (model *Model) SetAppName(appName string) {
	model.appNameText = appName
}
