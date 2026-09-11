// Package library implements the view responsible for rendering and browsing the user's processed library.
package library

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/app/components/card"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// New returns a Model for the given library pointer, with a default theme.
func New(defaultKeyMap keymap.KeyMap, library *audio.Library) *Model {
	model := &Model{
		library:         library,
		artistAlbumCard: card.New(),
		artistAlbumMode: artistList,
		keyMap:          defaultKeyMap,
		style:           newStyle(theme.Default()),
	}

	model.artistAlbumCard.SetBottomTexts([]string{model.artistAlbumLabel()}, card.RightToLeft)
	model.artistAlbumCard.SetFocused(model.cardCursorPosition == cardArtistAlbum)

	return model
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
	model.artistAlbumCard.ApplyTheme(resolvedTheme)
}

// ApplyKeyMap stores the keymap used to navigate the cards lists.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// HandleMessage handles keyboard navigation for the cards.
func (model *Model) HandleMessage(message tea.Msg) action.Action {
	keyPress, ok := message.(tea.KeyPressMsg)
	if !ok {
		return action.NoAction{}
	}

	switch {
	case key.Matches(keyPress, model.keyMap.MoveUp):
		model.moveCursorVertically(-1)
	case key.Matches(keyPress, model.keyMap.MoveDown):
		model.moveCursorVertically(1)
	case key.Matches(keyPress, model.keyMap.MoveRight):
		model.moveCursorHorizontally(1)
	case key.Matches(keyPress, model.keyMap.MoveLeft):
		model.moveCursorHorizontally(1)
	}

	return action.NoAction{}
}

func (model *Model) artistAlbumLabel() string {
	switch model.artistAlbumMode {
	case artistList:
		return "Artist"
	case albumList:
		return "Album"
	default:
		return "unknown"
	}
}
