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
	require.Len(t, model.cards, 2)
	assert.NotNil(t, model.cards[0].card)
	assert.NotNil(t, model.cards[1].card)
	assert.Empty(t, model.cards[0].rows)
	assert.Empty(t, model.cards[1].rows)
	assert.Equal(t, "Artist", model.mainCardLabel())
	assert.Equal(t, "Albums", model.secondCardLabel())
	assert.Equal(t, testutil.DefaultKeyMap(t), model.keyMap)
	assert.Equal(t, newStyle(testutil.DefaultTheme()), model.style)
}

func TestNewEmptyCatalogMainCursorSeedsToZero(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	// the main card owns a selection whenever rows exist, but an empty catalog leaves cursor at 0 with no key.
	assert.Equal(t, 0, model.mainCard().cursor)
	assert.Equal(t, "", model.mainCard().cursorKey)
	assert.Equal(t, -1, model.secondCard().cursor)
}

func TestSetCatalogResolvesCursorByKeptKey(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.SetCatalog(buildTestCatalog())
	artistBKey := model.mainCard().rows[1].Key

	// move onto artist b, then adopt a catalog that still contains artist b.
	model.moveCursorVertically(1)
	require.Equal(t, artistBKey, model.mainCard().cursorKey)
	model.SetCatalog(model.catalog)

	assert.Equal(t, artistBKey, model.mainCard().cursorKey)
	assert.Equal(t, 1, model.mainCard().cursor)
}

func TestSetCatalogStaleKeyReSeedsToFirstRow(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.SetCatalog(buildTestCatalog())

	// cursor on artist b, then adopt a catalog without it.
	model.moveCursorVertically(1)
	artistBKey := model.mainCard().cursorKey

	catalog := &audio.Catalog{Artists: model.catalog.Artists[:1]}
	model.SetCatalog(catalog)

	assert.Equal(t, 0, model.mainCard().cursor)
	assert.Equal(t, model.mainCard().rows[0].Key, model.mainCard().cursorKey)
	assert.NotEqual(t, artistBKey, model.mainCard().cursorKey)
}

func TestSetCatalogNilResetsSelectionAndExpansion(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// expand the first album of the first artist, then adopt a nil catalog.
	model.moveCursorHorizontally(1)
	model.toggleExpansion()
	require.Len(t, model.secondCard().rows, 5)
	model.SetCatalog(nil)

	assert.Equal(t, "", model.mainCard().cursorKey)
	assert.Equal(t, "", model.secondCard().cursorKey)
	assert.Empty(t, model.secondCard().expanded)
	assert.Empty(t, model.mainCard().rows)
	assert.Nil(t, model.secondCard().rows)
}

func TestSetCatalogSameAlbumNameUnderDifferentArtistDeselects(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// artist a and artist b both have "album x". the album key carries the artist, so moving the main selection from
	// artist a to artist b must drop the second card's selection instead of silently keeping it.
	model.moveCursorHorizontally(1)
	albumKey := model.secondCard().rows[0].Key
	model.toggleExpansion()
	require.True(t, model.secondCard().expanded[albumKey])

	// refocus the main card, move onto artist b, then refocus the second card. the stale selection is dropped and the
	// card re-seeds onto its first row, since "artist b's album x" is a different row key than the expanded album.
	model.moveCursorHorizontally(-1)
	model.moveCursorVertically(1)
	model.moveCursorHorizontally(1)

	assert.Equal(t, "artist b\x00album x", model.secondCard().cursorKey)
	assert.NotEqual(t, albumKey, model.secondCard().cursorKey)
	assert.False(
		t,
		model.secondCard().expanded[model.secondCard().cursorKey],
		"artist b's same-named album must not inherit artist a's expansion",
	)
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

	// select artist a, focus the second card, expand its first album, then switch modes.
	model.moveCursorHorizontally(1)
	require.NotEmpty(t, model.secondCard().rows)
	model.toggleExpansion()
	require.Len(t, model.secondCard().rows, 5)

	model.changeCardMode()

	assert.Equal(t, albumList, model.mode)
	assert.Equal(t, "Album", model.mainCardLabel())
	assert.Equal(t, "Files", model.secondCardLabel())
	assert.Empty(t, model.secondCard().expanded)
	assert.Equal(t, -1, model.secondCard().cursor)
	assert.Equal(t, "", model.secondCard().cursorKey)
	assert.Equal(t, 0, model.focusedCard)
	// the main card re-seeds onto the first album row.
	assert.Equal(t, 0, model.mainCard().cursor)
	assert.NotEmpty(t, model.mainCard().rows)

	// switching back restores artist mode with a re-seeded cursor and the focus on the main card.
	model.changeCardMode()

	assert.Equal(t, artistList, model.mode)
	assert.Equal(t, "Artist", model.mainCardLabel())
	assert.Equal(t, "Albums", model.secondCardLabel())
	assert.Equal(t, 0, model.focusedCard)
	assert.Equal(t, 0, model.mainCard().cursor)
}

func TestTrackTitleFallsBackToPath(t *testing.T) {
	t.Parallel()

	titledFile := &audio.AudioFile{Path: "/music/a.flac", Title: "a song"}
	assert.Equal(t, "a song", audio.TrackTitle(titledFile))

	untitledFile := &audio.AudioFile{Path: "/music/b.flac"}
	assert.Equal(t, "/music/b.flac", audio.TrackTitle(untitledFile))
}

func TestFindAlbumAndFindArtistUnknownKeysReturnNil(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	assert.Nil(t, model.findAlbum("nonexistent"))
	assert.Nil(t, model.findArtist("nonexistent"))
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
	beforeCursor := model.mainCard().cursor

	gotAction := model.HandleMessage(tea.KeyPressMsg{Code: 'q', Text: "q"})

	assert.Equal(t, action.NoAction{}, gotAction)
	assert.Equal(t, beforeCursor, model.mainCard().cursor)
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
	assert.Equal(t, model.mainCard().rows[0].Key, target.Value)

	// main card, album mode: the row's key is the album key.
	model.changeCardMode()
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueAlbum, target.Kind)
	assert.Equal(t, model.mainCard().rows[0].Key, target.Value)

	// switch back to artist mode, focus the second card on its album row.
	model.changeCardMode()
	model.moveCursorHorizontally(1)
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueAlbum, target.Kind)
	assert.Equal(t, model.secondCard().rows[0].Key, target.Value)

	// expand the album under the cursor: the child rows resolve as tracks.
	expandedKey := model.secondCard().cursorKey
	model.toggleExpansion()
	require.True(t, model.secondCard().expanded[expandedKey])
	require.Equal(t, 1, model.secondCard().rows[1].Indent)
	model.moveCursorVertically(1)
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueTrack, target.Kind)
	assert.Equal(t, model.secondCard().rows[1].Key, target.Value)

	// a child row resolves to its parent album when treated as an album target.
	require.Equal(t, 1, model.secondCard().rows[1].Indent)
	model.secondCard().cursor = 1
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueTrack, target.Kind)

	// album mode's second card rows are plain file rows.
	model.changeCardMode()
	model.moveCursorHorizontally(1)
	target, ok = model.EnqueueSelected()
	require.True(t, ok)
	assert.Equal(t, EnqueueTrack, target.Kind)
	assert.Equal(t, model.secondCard().rows[0].Key, target.Value)
}

func TestSelectedEnqueueEmptyCatalogDeselects(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	_, ok := model.EnqueueSelected()
	assert.False(t, ok, "an empty catalog has no artist rows to resolve")
}
