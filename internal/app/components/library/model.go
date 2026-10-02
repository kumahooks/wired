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

// New returns a Model rendering an empty library.
func New(defaultKeyMap keymap.KeyMap) *Model {
	model := &Model{
		catalog:     &audio.Catalog{},
		mode:        artistList,
		focusedCard: 0,
		keyMap:      defaultKeyMap,
		style:       newStyle(theme.Default()),
	}

	mainCard := listCard{card: card.New(), expanded: map[string]bool{}}
	secondCard := listCard{card: card.New(), expanded: map[string]bool{}}
	model.cards = []listCard{mainCard, secondCard}

	model.cards[0].card.SetBottomTexts([]string{model.mainCardLabel()}, card.RightToLeft)
	model.cards[1].card.SetBottomTexts([]string{model.secondCardLabel()}, card.RightToLeft)

	model.rebuildCards()

	return model
}

// SetCatalog swaps the view's catalog and resolves both cards' cursors against the new content. A cursor whose
// row key still exists keeps its position, otherwise the main card re-seeds onto the first row and the second card deselects.
func (model *Model) SetCatalog(catalog *audio.Catalog) {
	if catalog == nil {
		catalog = &audio.Catalog{}

		model.secondCard().expanded = map[string]bool{}
		model.secondCard().cursorKey = ""
		model.mainCard().cursorKey = ""
	}

	model.catalog = catalog
	model.rebuildCards()
}

// Catalog returns the catalog the view currently renders from.
func (model *Model) Catalog() *audio.Catalog {
	return model.catalog
}

// EnqueueSelected returns the enqueue target under the focused card's cursor.
func (model *Model) EnqueueSelected() (EnqueueTarget, bool) {
	// in the main card either all of an artist's album will be enqueued, or all of an album's tracks.
	if model.focusedCard == 0 {
		mainCard := model.mainCard()
		if mainCard.cursor < 0 || mainCard.cursor >= len(mainCard.rows) {
			return EnqueueTarget{}, false
		}

		if model.mode == albumList {
			return EnqueueTarget{Kind: EnqueueAlbum, Value: mainCard.rows[mainCard.cursor].Key}, true
		}

		return EnqueueTarget{Kind: EnqueueArtist, Value: mainCard.rows[mainCard.cursor].Key}, true
	}

	// in the second card either it's enqueueing all of an album's tracks, or a single one.
	secondCard := model.secondCard()
	if secondCard.cursor < 0 || secondCard.cursor >= len(secondCard.rows) {
		return EnqueueTarget{}, false
	}

	// an unindented row is an album row, while a child row is a track.
	if model.mode == artistList && secondCard.rows[secondCard.cursor].Indent == 0 {
		albumKey, ok := model.albumKeyAtRow()
		if !ok {
			return EnqueueTarget{}, false
		}

		return EnqueueTarget{Kind: EnqueueAlbum, Value: albumKey}, true
	}

	return EnqueueTarget{Kind: EnqueueTrack, Value: secondCard.rows[secondCard.cursor].Key}, true
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)

	for index := range model.cards {
		model.cards[index].card.ApplyTheme(resolvedTheme)
	}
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
		model.moveCursorHorizontally(-1)
	case key.Matches(keyPress, model.keyMap.Select):
		model.toggleExpansion()
	case key.Matches(keyPress, model.keyMap.ChangeMode):
		model.changeCardMode()
	}

	return action.NoAction{}
}

// rebuildCards rebuilds both cards' logical rows from the catalog and resolves each card's cursor against the rows it built.
func (model *Model) rebuildCards() {
	mainCard := model.mainCard()
	mainCard.rows = model.buildMainCardRows()
	mainCard.cursor = resolveCursorByKey(mainCard.cursorKey, mainCard.rows)
	if mainCard.cursor < 0 {
		// the main card's cursor always owns a selection, so it seeds onto the first row after an unresolved key.
		mainCard.cursor = 0
	}
	mainCard.cursorKey = rowKeyAt(mainCard.rows, mainCard.cursor)

	secondCard := model.secondCard()
	secondCard.rows = model.buildSecondCardRows()
	secondCard.cursor = resolveCursorByKey(secondCard.cursorKey, secondCard.rows)
	secondCard.cursorKey = rowKeyAt(secondCard.rows, secondCard.cursor)

	model.pushCards()
}

// buildMainCardRows builds the main card's rows from the catalog.
func (model *Model) buildMainCardRows() []card.Row {
	if model.mode == albumList {
		rows := make([]card.Row, 0, len(model.catalog.Albums))
		for _, album := range model.catalog.Albums {
			rows = append(rows, card.Row{Text: album.Name, Key: album.Key})
		}

		return rows
	}

	rows := make([]card.Row, 0, len(model.catalog.Artists))
	for _, artist := range model.catalog.Artists {
		rows = append(rows, card.Row{Text: artist.Name, Key: artist.Key})
	}

	return rows
}

// buildSecondCardRows builds the second card's rows.
// - In artist mode it lists the albums of the artist under the main card's cursor, each expanded album followed by its
// indented file rows.
// - In album mode it lists the files of the album under the main card's cursor.
func (model *Model) buildSecondCardRows() []card.Row {
	secondCard := model.secondCard()
	mainRows := model.mainCard().rows
	if len(mainRows) == 0 || model.mainCard().cursor < 0 {
		return nil
	}

	selectedKey := mainRows[model.mainCard().cursor].Key

	// in album mode, the files of the selected album render as plain rows.
	if model.mode == albumList {
		albumEntry := model.findAlbum(selectedKey)
		if albumEntry == nil {
			return nil
		}

		rows := make([]card.Row, 0, len(albumEntry.Files))
		for _, file := range albumEntry.Files {
			rows = append(rows, card.Row{Text: audio.TrackTitle(file), Key: file.Path})
		}

		return rows
	}

	// in artist mode, the selected artist's albums are rendered.
	artistEntry := model.findArtist(selectedKey)
	if artistEntry == nil {
		return nil
	}

	var rows []card.Row
	for _, albumEntry := range artistEntry.Albums {
		row := card.Row{Text: albumEntry.Name, Key: albumEntry.Key}

		// albums can be expanded to visualize the tracks within.
		if secondCard.expanded[albumEntry.Key] {
			row.Text = "- " + row.Text
		} else {
			row.Text = "+ " + row.Text
		}
		rows = append(rows, row)

		if !secondCard.expanded[albumEntry.Key] {
			continue
		}

		// an expanded album renders its files inline, one indented row per file.
		for _, file := range albumEntry.Files {
			rows = append(rows, card.Row{Text: audio.TrackTitle(file), Key: file.Path, Indent: 1})
		}
	}

	return rows
}

// pushCards pushes both cards' rows and focus state into their card models for rendering. The main card's cursor always
// renders, focused or not. The second card's cursor only is rendered when the second card is focused.
func (model *Model) pushCards() {
	model.mainCard().card.SetRows(model.mainCard().rows)
	model.mainCard().card.SetFocusedRow(model.mainCard().cursor)
	model.mainCard().card.SetFocused(model.focusedCard == 0)
	model.mainCard().card.SetAlwaysRenderCursor(true)

	model.secondCard().card.SetRows(model.secondCard().rows)
	model.secondCard().card.SetFocusedRow(model.secondCard().cursor)
	model.secondCard().card.SetFocused(model.focusedCard == 1)
	model.secondCard().card.SetAlwaysRenderCursor(false)
}

func (model *Model) mainCard() *listCard {
	return &model.cards[0]
}

func (model *Model) secondCard() *listCard {
	return &model.cards[1]
}

// mainCardLabel returns the main card's bottom border label for its current mode.
func (model *Model) mainCardLabel() string {
	if model.mode == albumList {
		return "Album"
	}

	return "Artist"
}

// secondCardLabel returns the second card's bottom border label for the main card's current mode.
func (model *Model) secondCardLabel() string {
	if model.mode == albumList {
		return "Files"
	}

	return "Albums"
}

func (model *Model) changeCardMode() {
	if model.mode == albumList {
		model.mode = artistList
	} else {
		model.mode = albumList
	}

	// the second card's content changes entirely between modes, so its expansion state resets, and its selection clears.
	secondCard := model.secondCard()
	secondCard.expanded = map[string]bool{}
	secondCard.cursor = -1
	secondCard.cursorKey = ""
	model.focusedCard = 0

	// the main card's cursorKey no longer exists in the new mode's rows, so rebuildCards re-seeds it onto the first row.
	model.mainCard().cursorKey = ""

	model.mainCard().card.SetBottomTexts([]string{model.mainCardLabel()}, card.RightToLeft)
	model.secondCard().card.SetBottomTexts([]string{model.secondCardLabel()}, card.RightToLeft)

	model.rebuildCards()
}

// findAlbum returns the catalog's album entry with the given key, or nil.
// TODO: this is O(n), in case this doesn't scale well, it's better to design this either against a map or use the fact
// the albums are sorted by name and do a binary search.
func (model *Model) findAlbum(albumKey string) *audio.AlbumEntry {
	for _, albumEntry := range model.catalog.Albums {
		if albumEntry.Key == albumKey {
			return albumEntry
		}
	}

	return nil
}

// findArtist returns the catalog's artist entry with the given key, or nil.
// TODO: this is O(n), in case this doesn't scale well, it's better to design this either against a map or use the fact
// the artists are sorted by name and do a binary search.
func (model *Model) findArtist(artistKey string) *audio.ArtistEntry {
	for _, artistEntry := range model.catalog.Artists {
		if artistEntry.Key == artistKey {
			return artistEntry
		}
	}

	return nil
}

// resolveCursorByKey resolves a cursor that must land on the row carrying cursorKey. An empty cursorKey deselects.
func resolveCursorByKey(cursorKey string, rows []card.Row) int {
	if cursorKey == "" {
		return -1
	}

	for index, row := range rows {
		if row.Key == cursorKey {
			return index
		}
	}

	return -1
}

// rowKeyAt returns the key of the row at the given index, or "" when the index holds no row.
func rowKeyAt(rows []card.Row, index int) string {
	if index < 0 || index >= len(rows) {
		return ""
	}

	return rows[index].Key
}
