// Package library implements the view responsible for rendering and browsing the user's processed library.
package library

import (
	"slices"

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

		artistAlbumMode:    artistList,
		cardCursorPosition: cardArtistAlbum,

		keyMap: defaultKeyMap,
		style:  newStyle(theme.Default()),
	}

	model.artistAlbumCard.SetBottomTexts([]string{model.artistAlbumLabel()}, card.RightToLeft)
	model.artistAlbumCard.SetFocused(model.cardCursorPosition == cardArtistAlbum)

	model.RefreshRows()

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

// HandleMessage handles keyboard navigation and actions for the cards.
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
	case key.Matches(keyPress, model.keyMap.ChangeMode):
		model.changeCardMode()
	}

	return action.NoAction{}
}

// RefreshRows recomputes the sorted artist and album row names and re-stamps the card's rows for the current mode and cursor.
func (model *Model) RefreshRows() {
	model.artistRowNames = sortedRows(model.library.ByArtist)
	model.albumRowNames = sortedRows(model.library.ByAlbum)

	model.clampArtistAlbumCardCursor()

	model.artistAlbumCard.SetRows(model.buildArtistAlbumCardRows())
	model.artistAlbumCard.SetFocusedRow(model.artistAlbumCardCursorPosition)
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

func (model *Model) changeCardMode() {
	// TODO: with different cards this will need to take that into account.
	if model.cardCursorPosition != cardArtistAlbum {
		return
	}

	if model.artistAlbumMode == albumList {
		model.artistAlbumMode = artistList
	} else {
		model.artistAlbumMode = albumList
	}

	model.artistAlbumCardCursorPosition = 0
	model.artistAlbumCard.SetBottomTexts([]string{model.artistAlbumLabel()}, card.RightToLeft)

	// TODO: is refreshing really necessary? because technically the library didn't change.
	model.RefreshRows()
}

// currentArtistAlbumCardRows returns the row names for the artist/album card's current mode.
func (model *Model) currentArtistAlbumCardRows() []string {
	if model.artistAlbumMode == albumList {
		return model.albumRowNames
	}

	return model.artistRowNames
}

// buildArtistAlbumCardRows builds the artist/album card's rows, marking the row under the cursor as focused.
func (model *Model) buildArtistAlbumCardRows() []card.Row {
	names := model.currentArtistAlbumCardRows()
	rows := make([]card.Row, 0, len(names))

	for index, name := range names {
		row := card.Row{Text: name, State: card.RowNormal}
		if index == model.artistAlbumCardCursorPosition {
			row.State = card.RowFocused
		}

		rows = append(rows, row)
	}

	return rows
}

// sortedRows returns the rows' keys in sorted order.
// TODO: introduce sort asc/desc modes.
func sortedRows(rows map[string][]*audio.AudioFile) []string {
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	return keys
}
