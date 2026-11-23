package library

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/testutil"
)

// testFiles is a small deterministic library fixture: two artists, two albums each, two files per album. One file has
// an empty title to exercise the path fallback in TrackTitle.
func testFiles() map[string]*audio.AudioFile {
	files := map[string]*audio.AudioFile{}
	artists := []string{"artist a", "artist b"}
	albums := []string{"album x", "album y"}

	for _, artist := range artists {
		for albumIndex, album := range albums {
			for trackIndex := range 2 {
				path := fmt.Sprintf("/music/%s/%s/%02d track.flac", artist, album, trackIndex+1)
				files[path] = &audio.AudioFile{
					Path:   path,
					Title:  fmt.Sprintf("%s %s track %d", artist, album, trackIndex+1),
					Artist: artist,
					Album:  album,
				}
			}

			// one untitled file per artist, in the first album only.
			if albumIndex == 0 {
				path := fmt.Sprintf("/music/%s/%s/09 untitled.flac", artist, albums[0])
				files[path] = &audio.AudioFile{Path: path, Title: "", Artist: artist, Album: albums[0]}
			}
		}
	}

	return files
}

// newTestModel returns a model over the testFiles catalog and the default keymap.
func newTestModel(t *testing.T) *Model {
	t.Helper()

	return New(testutil.DefaultKeyMap(t))
}

// newPopulatedTestModel returns a model with the test catalog already set.
func newPopulatedTestModel(t *testing.T) *Model {
	t.Helper()

	model := newTestModel(t)
	model.SetCatalog(buildTestCatalog())
	return model
}

func buildTestCatalog() *audio.Catalog {
	library := audio.NewLibrary()
	for path, file := range testFiles() {
		library.File[path] = file
	}

	return audio.BuildCatalog(library)
}

func TestNewSeedsEmptyDefaults(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	assert.Equal(t, artistList, model.mode)
	assert.NotNil(t, model.mainCard.card)
	assert.NotNil(t, model.albumCard)
	assert.Empty(t, model.mainCard.rows)
	assert.Equal(t, 0, model.albumCard.RowCount())
	assert.Equal(t, "Artist", model.mainCardLabel())
	assert.Equal(t, "Albums", model.secondCardLabel())
	assert.Equal(t, testutil.DefaultKeyMap(t), model.keyMap)
	assert.Equal(t, newStyle(testutil.DefaultTheme()), model.style)
}

func TestNewEmptyCatalogMainCursorSeedsToZero(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	// the main card owns a selection whenever rows exist, but an empty catalog leaves cursor at 0 with no key.
	assert.Equal(t, 0, model.mainCard.cursor)
	assert.Equal(t, "", model.mainCard.cursorKey)
	assert.Equal(t, -1, model.albumCard.Cursor())
}

func TestSetCatalogResolvesCursorByKeptKey(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.SetCatalog(buildTestCatalog())
	artistBKey := model.mainCard.rows[1].Key

	// move onto artist b, then adopt a catalog that still contains artist b.
	model.moveCursorVertically(1)
	require.Equal(t, artistBKey, model.mainCard.cursorKey)
	model.SetCatalog(model.catalog)

	assert.Equal(t, artistBKey, model.mainCard.cursorKey)
	assert.Equal(t, 1, model.mainCard.cursor)
}

func TestSetCatalogStaleKeyReSeedsToFirstRow(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.SetCatalog(buildTestCatalog())

	// cursor on artist b, then adopt a catalog without it.
	model.moveCursorVertically(1)
	artistBKey := model.mainCard.cursorKey

	catalog := &audio.Catalog{Artists: model.catalog.Artists[:1]}
	model.SetCatalog(catalog)

	assert.Equal(t, 0, model.mainCard.cursor)
	assert.Equal(t, model.mainCard.rows[0].Key, model.mainCard.cursorKey)
	assert.NotEqual(t, artistBKey, model.mainCard.cursorKey)
}

func TestHandleMessageReturnsSelectionChangedActionOnlyWhenVisibleAlbumsChange(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetViewport(120, 40)
	model.SetCoverSupport(true)
	require.NotEmpty(t, model.albumCard.VisibleAlbumKeys())

	// moving the main card changes the selected artist and therefore the album sections.
	assert.IsType(t, action.LibrarySelectionChangedAction{}, model.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"}))

	// switching focus does not change the visible albums.
	assert.IsType(t, action.NoAction{}, model.HandleMessage(tea.KeyPressMsg{Code: 'l', Text: "l"}))

	// moving inside the album card keeps the same visible albums because they all fit.
	assert.IsType(t, action.NoAction{}, model.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"}))

	// switching back to the main card does not change the visible albums either.
	assert.IsType(t, action.NoAction{}, model.HandleMessage(tea.KeyPressMsg{Code: 'h', Text: "h"}))

	// toggling the mode replaces the album sections.
	assert.IsType(t, action.LibrarySelectionChangedAction{}, model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyTab}))
}

func TestSetCatalogNilResetsSelection(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// select a track in the album card, then adopt a nil catalog.
	model.moveCursorHorizontally(1)
	model.moveCursorVertically(1)
	require.NotEqual(t, -1, model.albumCard.Cursor())
	model.SetCatalog(nil)

	assert.Equal(t, "", model.mainCard.cursorKey)
	assert.Equal(t, -1, model.albumCard.Cursor())
	assert.Empty(t, model.mainCard.rows)
	assert.Equal(t, 0, model.albumCard.RowCount())
}

func TestSetCatalogStaleSecondCardKeyDeselects(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// select a track under artist a, then move the main selection onto artist b. artist a's file key no longer exists,
	// so the album card's selection drops instead of silently keeping it.
	model.moveCursorHorizontally(1)
	model.moveCursorVertically(1)
	require.NotEqual(t, -1, model.albumCard.Cursor())

	model.moveCursorHorizontally(-1)
	model.moveCursorVertically(1)

	assert.Equal(t, -1, model.albumCard.Cursor())
	_, ok := model.albumCard.Selected()
	assert.False(t, ok)
}

func TestApplyThemeRebuildsStyleAndCards(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	customTheme := testutil.CustomTheme()

	model.ApplyTheme(customTheme)

	assert.Equal(t, newStyle(customTheme), model.style)
}

func TestApplyKeyMapStoresKeyMap(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	model.ApplyKeyMap(testutil.DefaultKeyMap(t))

	assert.Equal(t, testutil.DefaultKeyMap(t), model.keyMap)
}

func TestChangeCardModeResetsSecondCardAndLabels(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// focus the album card and select one of its rows, then switch modes.
	model.moveCursorHorizontally(1)
	require.NotEqual(t, 0, model.albumCard.RowCount())
	model.moveCursorVertically(1)

	model.changeCardMode()

	assert.Equal(t, albumList, model.mode)
	assert.Equal(t, "Album", model.mainCardLabel())
	assert.Equal(t, "Files", model.secondCardLabel())
	assert.Equal(t, -1, model.albumCard.Cursor())
	assert.Equal(t, 0, model.focusedCard)
	// the main card re-seeds onto the first album row.
	assert.Equal(t, 0, model.mainCard.cursor)
	assert.NotEmpty(t, model.mainCard.rows)

	// switching back restores artist mode with a re-seeded cursor and the focus on the main card.
	model.changeCardMode()

	assert.Equal(t, artistList, model.mode)
	assert.Equal(t, "Artist", model.mainCardLabel())
	assert.Equal(t, "Albums", model.secondCardLabel())
	assert.Equal(t, 0, model.focusedCard)
	assert.Equal(t, 0, model.mainCard.cursor)
}

func TestTrackTitleFallsBackToPath(t *testing.T) {
	t.Parallel()

	titledFile := &audio.AudioFile{Path: "/music/a.flac", Title: "a song"}
	assert.Equal(t, "a song", audio.TrackTitle(titledFile))

	untitledFile := &audio.AudioFile{Path: "/music/b.flac"}
	assert.Equal(t, "/music/b.flac", audio.TrackTitle(untitledFile))
}

func TestBuildMainCardRowsIncludesColumnCounts(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	require.NotEmpty(t, model.mainCard.rows)
	assert.Equal(t, []string{"artist a", "2", "5"}, model.mainCard.rows[0].Columns)

	model.changeCardMode()

	require.NotEmpty(t, model.mainCard.rows)
	assert.Equal(t, []string{"album x", "3"}, model.mainCard.rows[0].Columns)
}

func TestFindAlbumAndFindArtistUnknownKeysReturnNil(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	assert.Nil(t, model.findAlbum("nonexistent"))
	assert.Nil(t, model.findArtist("nonexistent"))
}

func TestFindAlbumUsesTheCatalogIndex(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	albumEntry := model.catalog.Albums[0]

	assert.Same(t, albumEntry, model.findAlbum(albumEntry.Key))

	model.SetCatalog(&audio.Catalog{})
	assert.Nil(t, model.findAlbum(albumEntry.Key), "a new catalog must drop stale album keys")
}

func TestHandleMessageNonKeyPressIsIgnored(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	gotAction := model.HandleMessage(tea.WindowSizeMsg{})

	assert.Equal(t, action.NoAction{}, gotAction)
}

func TestHandleMessageUnmappedKeyIsNoOp(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	beforeCursor := model.mainCard.cursor

	gotAction := model.HandleMessage(tea.KeyPressMsg{Code: 'q', Text: "q"})

	assert.Equal(t, action.NoAction{}, gotAction)
	assert.Equal(t, beforeCursor, model.mainCard.cursor)
}

func TestCatalogReturnsSetCatalog(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	catalog := buildTestCatalog()

	model.SetCatalog(catalog)

	assert.Equal(t, catalog, model.Catalog())
}

func TestSelectedEnqueueResolvesPerCardAndIndent(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// main card, artist mode: the row's key is the artist key.
	target, ok := model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueArtist, target.Kind)
	assert.Equal(t, model.mainCard.rows[0].Key, target.Value)

	// main card, album mode: the row's key is the album key.
	model.changeCardMode()
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueAlbum, target.Kind)
	assert.Equal(t, model.mainCard.rows[0].Key, target.Value)

	// switch back to artist mode, focus the album card on its first album header row.
	model.changeCardMode()
	model.moveCursorHorizontally(1)
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueAlbum, target.Kind)
	assert.Equal(t, model.catalog.Artists[0].Albums[0].Key, target.Value)

	// the child rows are always expanded, so the next row resolves as a track.
	model.moveCursorVertically(1)
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueTrack, target.Kind)
	assert.Equal(t, model.catalog.Artists[0].Albums[0].Files[0].Path, target.Value)

	// album mode's album card rows are plain file rows.
	model.changeCardMode()
	model.moveCursorHorizontally(1)
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueTrack, target.Kind)
	assert.Equal(t, model.catalog.Albums[0].Files[0].Path, target.Value)
}

func TestSelectedTrackPathResolvesOnlyTrackRows(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	_, ok := model.SelectedTrackPath()
	assert.False(t, ok, "an empty catalog has no track to resolve")

	model = newPopulatedTestModel(t)

	_, ok = model.SelectedTrackPath()
	assert.False(t, ok, "the main card's cursor must not resolve to a track")

	model.moveCursorHorizontally(1)
	_, ok = model.SelectedTrackPath()
	assert.False(t, ok, "an album header row must not resolve to a track")

	model.moveCursorVertically(1)
	trackPath, ok := model.SelectedTrackPath()
	require.True(t, ok)
	assert.Equal(t, model.catalog.Artists[0].Albums[0].Files[0].Path, trackPath)

	// the album card keeps its track selection, but the main card owns the cursor again.
	model.moveCursorHorizontally(-1)
	_, ok = model.SelectedTrackPath()
	assert.False(t, ok, "the album card's track must not resolve while the main card is focused")
	model.moveCursorHorizontally(1)

	// album mode's album card rows are plain file rows.
	model.changeCardMode()
	model.moveCursorHorizontally(1)
	trackPath, ok = model.SelectedTrackPath()
	require.True(t, ok)
	assert.Equal(t, model.catalog.Albums[0].Files[0].Path, trackPath)
}

func TestSelectedEnqueueEmptyCatalogDeselects(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	_, ok := model.EnqueueSelected()
	assert.False(t, ok, "an empty catalog has no artist rows to resolve")
}
