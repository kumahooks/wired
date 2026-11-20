package library

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
	"wired/internal/core/testutil"
)

// press sends the key to HandleMessage and returns the model.
func press(model *Model, code rune) *Model {
	model.HandleMessage(tea.KeyPressMsg{Code: code, Text: string(code)})

	return model
}

func TestHandleMessageMoveCursorVerticallyWraps(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	rowCount := len(model.mainCard.rows)
	require.Greater(t, rowCount, 1)

	// wrap up from row 0 to the last row.
	press(model, 'h')
	press(model, 'k')
	assert.Equal(t, rowCount-1, model.mainCard.cursor)

	// wrap down from the last row to row 0.
	press(model, 'j')
	assert.Equal(t, 0, model.mainCard.cursor)

	// plain movement one row down.
	press(model, 'j')
	assert.Equal(t, 1, model.mainCard.cursor)
}

func TestHandleMessageVerticallyFromNoSelectionSeeds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		code       rune
		wantCursor int
	}{
		{name: "down seeds the first row", code: 'j', wantCursor: 0},
		{name: "up seeds the last row", code: 'k', wantCursor: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newPopulatedTestModel(t)
			model.mainCard.cursor = -1

			press(model, test.code)

			assert.Equal(t, test.wantCursor, model.mainCard.cursor)
			assert.Equal(t, model.mainCard.rows[test.wantCursor].Key, model.mainCard.cursorKey)
		})
	}
}

func TestHandleMessageVerticallySingleRowStaysAtZero(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.catalog = &audio.Catalog{
		Artists: []*audio.ArtistEntry{{Key: "solo", Name: "solo"}},
	}
	model.rebuildCards()

	press(model, 'j')
	press(model, 'k')

	assert.Equal(t, 0, model.mainCard.cursor)
}

func TestHandleMessageVerticallyEmptyFocusedCardIsNoOp(t *testing.T) {
	t.Parallel()

	// the main card over an empty catalog has no rows.
	model := newTestModel(t)
	press(model, 'j')
	press(model, 'k')
	assert.Equal(t, 0, model.mainCard.cursor)

	// the second card is empty when the selected artist has no albums (built manually here).
	emptyArtistModel := newTestModel(t)
	emptyArtistModel.catalog = &audio.Catalog{
		Artists: []*audio.ArtistEntry{{Key: "solo", Name: "solo"}},
	}
	emptyArtistModel.rebuildCards()
	emptyArtistModel.moveCursorHorizontally(1)

	press(emptyArtistModel, 'j')
	assert.Equal(t, -1, emptyArtistModel.albumCard.Cursor())
}

func TestHandleMessageMainCursorChangeRebuildsSecondCard(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	firstSelection, ok := model.albumCard.Selected()
	require.True(t, ok)

	// refocus the main card, move onto artist b, while the album card's content must be rebuilt for artist b.
	model.moveCursorHorizontally(-1)
	model.moveCursorVertically(1)
	model.albumCard.SeedSelection()

	secondSelection, ok := model.albumCard.Selected()
	require.True(t, ok)
	assert.NotEqual(t, firstSelection.AlbumKey, secondSelection.AlbumKey)
	assert.Contains(t, secondSelection.AlbumKey, "artist b")
}

func TestHandleMessageHorizontallyClampsAtCardBounds(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// clamped left at the main card.
	press(model, 'h')
	assert.Equal(t, 0, model.focusedCard)
	press(model, 'h')
	assert.Equal(t, 0, model.focusedCard)

	// clamped right at the second card.
	press(model, 'l')
	assert.Equal(t, 1, model.focusedCard)
	press(model, 'l')
	assert.Equal(t, 1, model.focusedCard)
}

func TestHandleMessageHorizontallySeedsNoSelection(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	press(model, 'l')

	assert.Equal(t, 0, model.albumCard.Cursor())
	_, ok := model.albumCard.Selected()
	assert.True(t, ok)
}

func TestHandleMessageHorizontallyOnEmptySecondCardKeepsNoSelection(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.catalog = &audio.Catalog{
		Artists: []*audio.ArtistEntry{{Key: "solo", Name: "solo"}},
	}
	model.rebuildCards()

	press(model, 'l')

	assert.Equal(t, 1, model.focusedCard)
	assert.Equal(t, -1, model.albumCard.Cursor())
}

func TestHandleMessageFocusMovesWithCursor(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	focusedRender := model.Render(80, 24)

	press(model, 'h')

	// after the horizontal move the second card renders unfocused (its border loses the focus styling).
	assert.Equal(t, 0, model.focusedCard)
	assert.NotEqual(t, focusedRender, model.Render(80, 24), "the focus change must be visible in the rendered output")
}

func TestHandleMessageSelectIsNoOp(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	before := model.albumCard.RowCount()

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(
		t,
		before,
		model.albumCard.RowCount(),
		"albums are always expanded, the select key must not change them",
	)
}

func TestHandleMessageVerticalOnChildRowsStaysInBounds(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	rowCount := model.albumCard.RowCount()
	require.Equal(t, 7, rowCount)

	// cursor onto the first child row, wrap down to the album row below, then wrap up across rows.
	press(model, 'j')
	assert.Equal(t, 1, model.albumCard.Cursor())
	press(model, 'k')
	assert.Equal(t, 0, model.albumCard.Cursor())

	// cursor on the last row, wrap down to row 0 and wrap up back to the last.
	model.moveCursorVertically(rowCount - 1)
	assert.Equal(t, rowCount-1, model.albumCard.Cursor())
	press(model, 'j')
	assert.Equal(t, 0, model.albumCard.Cursor())
	press(model, 'k')
	assert.Equal(t, rowCount-1, model.albumCard.Cursor())
}

func TestChangeCardModeResetsSecondCardSelection(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	model.moveCursorVertically(1)
	require.Equal(t, 1, model.albumCard.Cursor())

	model.changeCardMode()

	assert.Equal(t, -1, model.albumCard.Cursor())
	_, ok := model.albumCard.Selected()
	assert.False(t, ok)
}

func TestChangeCardModeReseedsSecondCardCursorFromOldKey(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	// wrap up onto the last row, a track of the second album, which is not present in the first album's file list.
	model.moveCursorVertically(-1)
	require.NotEqual(t, -1, model.albumCard.Cursor())

	model.changeCardMode()

	// the album mode's rows are the first album's file paths, so the stale second-album key resolves nowhere.
	assert.Equal(t, -1, model.albumCard.Cursor())
	_, ok := model.albumCard.Selected()
	assert.False(t, ok)
}

func TestChangeCardModeResetsFocusToMainCard(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	require.Equal(t, 1, model.focusedCard)

	model.changeCardMode()

	assert.Equal(t, 0, model.focusedCard)
}

func TestHandleMessageDefaultKeyMapBindings(t *testing.T) {
	t.Parallel()

	defaultKeyMap := testutil.DefaultKeyMap(t)

	assert.True(t, key.Matches(tea.KeyPressMsg{Code: 'h', Text: "h"}, defaultKeyMap.MoveLeft), "h must be MoveLeft")
	assert.True(t, key.Matches(tea.KeyPressMsg{Code: 'l', Text: "l"}, defaultKeyMap.MoveRight), "l must be MoveRight")
	assert.True(t, key.Matches(tea.KeyPressMsg{Code: 'k', Text: "k"}, defaultKeyMap.MoveUp), "k must be MoveUp")
	assert.True(t, key.Matches(tea.KeyPressMsg{Code: 'j', Text: "j"}, defaultKeyMap.MoveDown), "j must be MoveDown")
	assert.True(t, key.Matches(tea.KeyPressMsg{Code: tea.KeyEnter}, defaultKeyMap.Select), "enter must be Select")
	assert.True(t, key.Matches(tea.KeyPressMsg{Code: tea.KeyTab}, defaultKeyMap.ChangeMode), "tab must be ChangeMode")
}
