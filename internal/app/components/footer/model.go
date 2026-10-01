// Package footer implements the footer bar.
package footer

import "wired/internal/core/theme"

// New returns a Model with mocked texts.
func New() *Model {
	return &Model{
		modeText:    "Idle",
		middleText:  "the quick brown fox jumps over the lazy dog",
		appNameText: "wire_d",
		style:       newStyle(theme.Default()),
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

// SetModeText replaces the bar's mode text.
func (model *Model) SetModeText(modeText string) {
	model.modeText = modeText
}
