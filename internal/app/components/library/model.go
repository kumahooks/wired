// Package library implements the view responsible for rendering and browsing the user's processed library.
package library

import (
	"slices"
	"strconv"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/app/components/albumcard"
	"wired/internal/app/components/box"
	"wired/internal/app/components/card"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// New returns a Model rendering an empty library.
func New(defaultKeyMap keymap.KeyMap) *Model {
	model := &Model{
		catalog:     &audio.Catalog{},
		albumByKey:  make(map[string]*audio.AlbumEntry),
		mode:        artistList,
		focusedCard: 0,
		keyMap:      defaultKeyMap,
		style:       newStyle(theme.Default()),
		mainCard:    &listCard{card: card.New()},
		albumCard:   albumcard.New(),
	}

	model.applyMainCardColumns()
	model.mainCard.card.SetBottomTexts([]string{model.mainCardLabel()}, box.RightToLeft)
	model.albumCard.SetBottomLabel(model.secondCardLabel())

	model.rebuildCards()

	return model
}

// SetCatalog swaps the view's catalog and resolves the cards' cursors against the new content. A cursor whose row key
// still exists keeps its position, otherwise the main card re-seeds onto the first row and the album card deselects.
func (model *Model) SetCatalog(catalog *audio.Catalog) {
	if catalog == nil {
		catalog = &audio.Catalog{}

		model.mainCard.cursorKey = ""
		model.albumCard.ClearSelection()
	}

	model.catalog = catalog
	model.rebuildAlbumIndex()
	model.rebuildCards()
}

// Catalog returns the catalog the view currently renders from.
func (model *Model) Catalog() *audio.Catalog {
	return model.catalog
}

// Album returns the catalog album with the given key, or nil.
func (model *Model) Album(albumKey string) *audio.AlbumEntry {
	return model.findAlbum(albumKey)
}

// EnqueueSelected returns the enqueue target under the focused card's cursor.
func (model *Model) EnqueueSelected() (EnqueueTarget, bool) {
	// in the main card either all of an artist's albums or all of an album's tracks will be enqueued.
	if model.focusedCard == 0 {
		if model.mainCard.cursor < 0 || model.mainCard.cursor >= len(model.mainCard.rows) {
			return EnqueueTarget{}, false
		}

		if model.mode == albumList {
			return EnqueueTarget{Kind: EnqueueAlbum, Value: model.mainCard.rows[model.mainCard.cursor].Key}, true
		}

		return EnqueueTarget{Kind: EnqueueArtist, Value: model.mainCard.rows[model.mainCard.cursor].Key}, true
	}

	// in the album card either it's enqueueing all of an album's tracks, or a single one.
	selection, ok := model.albumCard.Selected()
	if !ok {
		return EnqueueTarget{}, false
	}

	if selection.IsAlbum {
		return EnqueueTarget{Kind: EnqueueAlbum, Value: selection.AlbumKey}, true
	}

	return EnqueueTarget{Kind: EnqueueTrack, Value: selection.TrackPath}, true
}

// SelectedTrackPath returns the file path under the focused album card's cursor. It returns false when the main card is
// focused, the selection is an album header, or there is no selection.
func (model *Model) SelectedTrackPath() (string, bool) {
	if model.focusedCard != 1 {
		return "", false
	}

	selection, ok := model.albumCard.Selected()
	if !ok || selection.IsAlbum {
		return "", false
	}

	return selection.TrackPath, true
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
	model.mainCard.card.ApplyTheme(resolvedTheme)
	model.albumCard.ApplyTheme(resolvedTheme)
}

// ApplyKeyMap stores the keymap used to navigate the card lists.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// SetCoverSupport forwards the terminal's placeholder support into the album card and reports whether it changed.
func (model *Model) SetCoverSupport(supported bool) bool {
	return model.albumCard.SetCoverSupport(supported)
}

// CoverCellSize returns the cover image's fixed width and height in terminal cells.
func (model *Model) CoverCellSize() (columns int, rows int) {
	return albumcard.CoverCellSize()
}

// SetCoverImage records the kitty image id an album renders.
func (model *Model) SetCoverImage(albumKey string, imageID int) {
	model.albumCard.SetCoverImage(albumKey, imageID)
}

// ClearCoverImage drops one album's rendered bitmap record.
func (model *Model) ClearCoverImage(albumKey string) {
	model.albumCard.ClearCoverImage(albumKey)
}

// ResetCoverImages drops every rendered bitmap record.
func (model *Model) ResetCoverImages() {
	model.albumCard.ResetCoverImages()
}

// VisibleAlbums returns the albums whose sections currently intersect the album card's viewport.
func (model *Model) VisibleAlbums() []*audio.AlbumEntry {
	albumKeys := model.albumCard.VisibleAlbumKeys()
	albums := make([]*audio.AlbumEntry, 0, len(albumKeys))
	for _, albumKey := range albumKeys {
		if albumEntry := model.findAlbum(albumKey); albumEntry != nil {
			albums = append(albums, albumEntry)
		}
	}

	return albums
}

// IsAlbumVisible reports whether an album currently intersects the album card's viewport.
func (model *Model) IsAlbumVisible(albumKey string) bool {
	return model.albumCard.IsAlbumVisible(albumKey)
}

// SetViewport pushes the album card's render size the scroll resolves against.
func (model *Model) SetViewport(windowWidth int, windowHeight int) {
	_, secondWidth, cardHeight := gridDimensions(windowWidth, windowHeight)
	model.albumCard.SetViewport(secondWidth, cardHeight)
}

// SetCoverFogged records whether a view overlay is fogging the base, so the album card skips its cover image rendering.
func (model *Model) SetCoverFogged(fogged bool) {
	model.albumCard.SetFogged(fogged)
}

// HandleMessage handles keyboard navigation and actions for the cards.
func (model *Model) HandleMessage(message tea.Msg) action.Action {
	keyPress, ok := message.(tea.KeyPressMsg)
	if !ok {
		return action.NoAction{}
	}

	previousVisibleAlbums := model.albumCard.VisibleAlbumKeys()

	handled := false
	switch {
	case key.Matches(keyPress, model.keyMap.MoveUp):
		model.moveCursorVertically(-1)
		handled = true
	case key.Matches(keyPress, model.keyMap.MoveDown):
		model.moveCursorVertically(1)
		handled = true
	case key.Matches(keyPress, model.keyMap.MoveRight):
		model.moveCursorHorizontally(1)
		handled = true
	case key.Matches(keyPress, model.keyMap.MoveLeft):
		model.moveCursorHorizontally(-1)
		handled = true
	case key.Matches(keyPress, model.keyMap.ChangeMode):
		model.changeCardMode()
		handled = true
	}

	if !handled || slices.Equal(previousVisibleAlbums, model.albumCard.VisibleAlbumKeys()) {
		return action.NoAction{}
	}

	return action.LibrarySelectionChangedAction{}
}

// rebuildCards rebuilds the main card's logical rows from the catalog, resolves its cursor, and re-derives the album
// card's sections from the resolved selection.
func (model *Model) rebuildCards() {
	model.mainCard.rows = model.buildMainCardRows()
	// the main card's cursor always owns a selection, so it seeds onto the first row after an unresolved key.
	model.mainCard.cursor = max(resolveCursorByKey(model.mainCard.cursorKey, model.mainCard.rows), 0)
	model.mainCard.cursorKey = rowKeyAt(model.mainCard.rows, model.mainCard.cursor)

	model.albumCard.SetSections(model.buildSections())
	model.pushCards()
}

// buildMainCardRows builds the main card's rows from the catalog.
func (model *Model) buildMainCardRows() []card.Row {
	if model.mode == albumList {
		rows := make([]card.Row, 0, len(model.catalog.Albums))
		for _, albumEntry := range model.catalog.Albums {
			rows = append(rows, card.Row{
				Columns: []string{albumEntry.Name, strconv.Itoa(len(albumEntry.Files))},
				Key:     albumEntry.Key,
			})
		}

		return rows
	}

	rows := make([]card.Row, 0, len(model.catalog.Artists))
	for _, artistEntry := range model.catalog.Artists {
		trackCount := 0
		for _, albumEntry := range artistEntry.Albums {
			trackCount += len(albumEntry.Files)
		}

		rows = append(rows, card.Row{
			Columns: []string{
				artistEntry.Name,
				strconv.Itoa(len(artistEntry.Albums)),
				strconv.Itoa(trackCount),
			},
			Key: artistEntry.Key,
		})
	}

	return rows
}

// applyMainCardColumns configures the main card's column headers, widths, and constraints for its current mode.
func (model *Model) applyMainCardColumns() {
	columns := artistModeColumns
	if model.mode == albumList {
		columns = albumModeColumns
	}

	model.mainCard.card.SetColumnHeaders(mainCardColumnHeaders(columns))
	model.mainCard.card.SetColumnWidths(mainCardColumnWidthPercents(columns))
	model.mainCard.card.SetColumnConstraints(mainCardColumnConstraints(columns))
}

// mainCardColumnHeaders returns the main card's column header labels, in render order.
func mainCardColumnHeaders(columns []mainCardColumn) []string {
	headers := make([]string, 0, len(columns))
	for _, column := range columns {
		headers = append(headers, column.header)
	}

	return headers
}

// mainCardColumnWidthPercents returns each main card column's width percent, in render order.
func mainCardColumnWidthPercents(columns []mainCardColumn) []int {
	percents := make([]int, 0, len(columns))
	for _, column := range columns {
		percents = append(percents, column.widthPercent)
	}

	return percents
}

// mainCardColumnConstraints returns each main card column's cap and overflow behavior, in render order.
func mainCardColumnConstraints(columns []mainCardColumn) []card.ColumnConstraint {
	constraints := make([]card.ColumnConstraint, 0, len(columns))
	for _, column := range columns {
		constraints = append(constraints, card.ColumnConstraint{
			MaxWidth:        column.maxWidth,
			AbsorbsOverflow: column.absorbsOverflow,
		})
	}

	return constraints
}

// buildSections builds the album card's sections from the main card's selection.
// - In album mode it is one headerless section listing the selected album's files.
// - In artist mode it is one section per album of the selected artist, each with a header of its album's name.
func (model *Model) buildSections() []albumcard.Section {
	mainRows := model.mainCard.rows
	if len(mainRows) == 0 || model.mainCard.cursor < 0 {
		return nil
	}

	selectedKey := mainRows[model.mainCard.cursor].Key

	// in album mode it just needs to render that album's tracks.
	if model.mode == albumList {
		albumEntry := model.findAlbum(selectedKey)
		if albumEntry == nil {
			return nil
		}

		return []albumcard.Section{{
			AlbumKey: albumEntry.Key,
			Tracks:   sectionsTracks(albumEntry.Files),
		}}
	}

	// in artist mode every album is rendered in its own section.
	artistEntry := model.findArtist(selectedKey)
	if artistEntry == nil {
		return nil
	}

	sections := make([]albumcard.Section, 0, len(artistEntry.Albums))
	for _, albumEntry := range artistEntry.Albums {
		sections = append(sections, albumcard.Section{
			Header:   albumEntry.Name,
			AlbumKey: albumEntry.Key,
			Tracks:   sectionsTracks(albumEntry.Files),
		})
	}

	return sections
}

// sectionsTracks maps an album's files into the album card's track view-model.
func sectionsTracks(files []*audio.AudioFile) []albumcard.Track {
	tracks := make([]albumcard.Track, 0, len(files))
	for _, file := range files {
		tracks = append(tracks, albumcard.Track{Title: audio.TrackTitle(file), Path: file.Path, Length: file.Length})
	}

	return tracks
}

// pushCards pushes the main card's rows and both cards' focus state into their models.
func (model *Model) pushCards() {
	model.mainCard.card.SetRows(model.mainCard.rows)
	model.mainCard.card.SetFocusedRow(model.mainCard.cursor)
	model.mainCard.card.SetFocused(model.focusedCard == 0)
	model.mainCard.card.SetAlwaysRenderCursor(true)

	model.albumCard.SetFocused(model.focusedCard == 1)
}

// mainCardLabel returns the main card's bottom border label for its current mode.
func (model *Model) mainCardLabel() string {
	if model.mode == albumList {
		return "Album"
	}

	return "Artist"
}

// secondCardLabel returns the album card's bottom border label for the main card's current mode.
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

	model.focusedCard = 0

	// the main card's cursorKey no longer exists in the new mode's rows, so rebuildCards re-seeds it onto the first row.
	model.mainCard.cursorKey = ""
	// the album card's content changes entirely between modes, so its selection clears.
	model.albumCard.ClearSelection()

	model.applyMainCardColumns()
	model.mainCard.card.SetBottomTexts([]string{model.mainCardLabel()}, box.RightToLeft)
	model.albumCard.SetBottomLabel(model.secondCardLabel())

	model.rebuildCards()
}

// rebuildAlbumIndex rebuilds the album lookup from the current catalog.
func (model *Model) rebuildAlbumIndex() {
	model.albumByKey = make(map[string]*audio.AlbumEntry, len(model.catalog.Albums))
	for _, albumEntry := range model.catalog.Albums {
		model.albumByKey[albumEntry.Key] = albumEntry
	}
}

// findAlbum returns the catalog's album entry with the given key, or nil.
func (model *Model) findAlbum(albumKey string) *audio.AlbumEntry {
	return model.albumByKey[albumKey]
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
