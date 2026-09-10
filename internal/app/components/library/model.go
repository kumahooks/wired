// Package library implements the view responsible for rendering the user's processed library.
package library

import (
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

func New(defaultKeyMap keymap.KeyMap, library *audio.Library) *Model {
	return &Model{
		library: library,
		keyMap:  defaultKeyMap,
		style:   newStyle(theme.Default()),
	}
}

func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
}

func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}
