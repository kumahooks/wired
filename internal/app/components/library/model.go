// Package library implements the view responsible for rendering and browsing the user's processed library.
package library

import (
	"slices"
	"strconv"
	"strings"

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
		library:     library,
		mode:        artistList,
		focusedCard: 0,
		keyMap:      defaultKeyMap,
		style:       newStyle(theme.Default()),
	}

	mainCard := listCard{card: card.New(), cursor: 0, expanded: map[string]bool{}}
	secondCard := listCard{card: card.New(), cursor: -1, expanded: map[string]bool{}}
	model.cards = []listCard{mainCard, secondCard}

	model.cards[0].card.SetBottomTexts([]string{model.mainCardLabel()}, card.RightToLeft)
	model.cards[0].card.SetFocused(true)

	model.cards[1].card.SetBottomTexts([]string{model.secondCardLabel()}, card.RightToLeft)

	model.RefreshRows()

	return model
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

// RefreshRows recomputes the active mode's sorted row names and rebuilds both cards' rows for the current cursors.
func (model *Model) RefreshRows() {
	if model.mode == albumList {
		model.albumRowNames = sortedRows(model.library.ByAlbum)
	} else {
		model.artistRowNames = sortedRows(model.library.ByArtist)
	}

	// the main card's cursor always owns a selection, so it seeds onto the first row after an earlier empty state.
	model.mainCard().cursor = resolveCursor(model.mainCard().cursor, len(model.mainCardRowsTexts()))
	if model.mainCard().cursor < 0 {
		model.mainCard().cursor = 0
	}

	mainRows := model.buildMainCardRows()
	secondRows := model.buildSecondCardRows()

	model.mainCard().card.SetRows(stampRows(mainRows, model.mainCard().cursor, model.focusedCard == 0))
	model.mainCard().card.SetFocusedRow(model.cards[0].cursor)
	model.mainCard().card.SetFocused(model.focusedCard == 0)

	model.secondCard().cursor = resolveCursor(model.secondCard().cursor, len(secondRows))
	model.secondCard().card.SetRows(stampRows(secondRows, model.secondCard().cursor, model.focusedCard == 1))
	model.secondCard().card.SetFocusedRow(model.cards[1].cursor)
	model.secondCard().card.SetFocused(model.focusedCard == 1)
}

// resolveCursor resolves a deselectable cursor against a row count. -1 is reserved to represent no selection.
func resolveCursor(cursor int, rowCount int) int {
	if rowCount == 0 || cursor < 0 {
		return -1
	}

	return min(cursor, rowCount-1)
}

// stampRows returns the rows with the cursor's row stamped as focused.
func stampRows(rows []card.Row, cursor int, showCursorOnRow bool) []card.Row {
	if showCursorOnRow {
		stampFocusedRow(rows, cursor)
	}

	return rows
}

// stampFocusedRow marks the row at the cursor index as focused.
func stampFocusedRow(rows []card.Row, index int) {
	if index >= 0 && index < len(rows) {
		rows[index].State = card.RowFocused
	}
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

	model.mainCard().cursor = 0

	// the second card's content changes entirely between modes, so its expansion state resets and its selection clears.
	secondCard := model.secondCard()
	secondCard.expanded = map[string]bool{}
	secondCard.cursor = -1
	secondCard.albumKeys = nil

	model.mainCard().card.SetBottomTexts([]string{model.mainCardLabel()}, card.RightToLeft)
	model.secondCard().card.SetBottomTexts([]string{model.secondCardLabel()}, card.RightToLeft)

	model.RefreshRows()
}

// mainCardRowsTexts returns the sorted rows for the main card's current mode.
func (model *Model) mainCardRowsTexts() []string {
	if model.mode == albumList {
		return model.albumRowNames
	}

	return model.artistRowNames
}

// buildMainCardRows builds the main card's rows, sorted.
func (model *Model) buildMainCardRows() []card.Row {
	rowsTexts := model.mainCardRowsTexts()
	rows := make([]card.Row, 0, len(rowsTexts))

	for _, text := range rowsTexts {
		rows = append(rows, card.Row{Text: text})
	}

	return rows
}

// buildSecondCardRows builds the second card's rows.
// - In artist mode it lists the albums of the artist under the main card's cursor, each expanded album followed by its
// indented file rows.
// - In album mode it lists the files of the album under the main card's cursor.
func (model *Model) buildSecondCardRows() []card.Row {
	secondCard := model.secondCard()
	mainCardRowsTexts := model.mainCardRowsTexts()
	if len(mainCardRowsTexts) == 0 {
		secondCard.albumKeys = nil
		return nil
	}

	var rows []card.Row
	secondCard.albumKeys = nil

	// If in album mode, retrieve the files of that album from the rendered key and return the files rows.
	if model.mode == albumList {
		renderedAlbumkey := mainCardRowsTexts[model.mainCard().cursor]
		files := model.library.ByAlbum[renderedAlbumkey]

		rows = make([]card.Row, 0, len(files))
		for _, file := range sortFiles(files) {
			rows = append(rows, card.Row{Text: model.rowTitle(file)})
		}

		return rows
	}

	// If in artist mode, it's basically the same, but with the nuance of the album expansion.
	artist := mainCardRowsTexts[model.mainCard().cursor]
	albumKeys := sortedAlbumKeys(artist, model.library.ByArtist[artist])

	rows = make([]card.Row, 0, len(albumKeys))
	for _, albumKey := range albumKeys {
		row := card.Row{}
		if secondCard.expanded[albumKey] {
			row.Text = "- " + albumDisplayName(albumKey)
		} else {
			row.Text = "+ " + albumDisplayName(albumKey)
		}
		rows = append(rows, row)

		secondCard.albumKeys = append(secondCard.albumKeys, albumKey)
		if !secondCard.expanded[albumKey] {
			continue
		}

		// if the album view is expanded, the files within the album are rendered.
		// TODO: this kind of sort operation shouldn't really be done here... eventually there will be different ways of sorting,
		// but it's important for the library data structures to already come sorted in some way, at least initially.
		for _, file := range sortFiles(model.library.ByAlbum[albumKey]) {
			rows = append(rows, card.Row{Text: model.rowTitle(file), Indent: 1})
		}
	}

	return rows
}

// albumDisplayName returns the album name out of an "artist:album" composite key.
// TODO: the composite key is cut on the first colon, so an album name containing a colon renders truncated at it.
func albumDisplayName(albumKey string) string {
	_, album, _ := strings.Cut(albumKey, ":")
	return album
}

// rowTitle returns the file's display title, falling back to its path when the title metatag is empty.
func (model *Model) rowTitle(file *audio.AudioFile) string {
	if file.Title == "" {
		return file.Path
	}

	return file.Title
}

// sortedAlbumKeys returns the distinct "artist:album" composite keys of the given files in sorted order, matching the
// ByAlbum map's keying so lookups resolve.
func sortedAlbumKeys(artist string, files []*audio.AudioFile) []string {
	seenAlbums := map[string]bool{}
	albumKeys := make([]string, 0, len(files))

	for _, file := range files {
		// TODO: files with an empty Album field are skipped. they should instead render as "unknown" album. maybe this is better
		// done at the audio parsing level?
		if file.Album == "" || seenAlbums[file.Album] {
			continue
		}

		seenAlbums[file.Album] = true
		// TODO: rendering artist:album is NOT the endgame goal here... but it's gonna be like this until this whole architecture
		// is settled. ideally the album name is what's gonna be rendered.
		albumKeys = append(albumKeys, artist+":"+file.Album)
	}

	slices.SortFunc(albumKeys, func(a string, b string) int {
		return strings.Compare(albumDisplayName(a), albumDisplayName(b))
	})

	return albumKeys
}

// sortFiles returns the files sorted by track number compared numerically, then title, then path.
// TODO: shouldn't this be under core/audio?
func sortFiles(files []*audio.AudioFile) []*audio.AudioFile {
	sortedFiles := slices.Clone(files)

	slices.SortFunc(sortedFiles, func(a *audio.AudioFile, b *audio.AudioFile) int {
		if c := compareTrackNumbers(a.Track, b.Track); c != 0 {
			return c
		}

		if c := strings.Compare(a.Title, b.Title); c != 0 {
			return c
		}

		return strings.Compare(a.Path, b.Path)
	})

	return sortedFiles
}

// compareTrackNumbers compares track strings numerically, falling back to a plain string compare when either side is not a number.
// TODO: shouldn't this be under core/audio?
func compareTrackNumbers(a string, b string) int {
	aTrack, aErr := strconv.Atoi(strings.TrimSpace(a))
	bTrack, bErr := strconv.Atoi(strings.TrimSpace(b))
	if aErr != nil || bErr != nil {
		return strings.Compare(a, b)
	}

	return aTrack - bTrack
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
