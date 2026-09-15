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
	rowCount := len(model.mainCard().rows)
	require.Greater(t, rowCount, 1)

	// wrap up from row 0 to the last row.
	press(model, 'h')
	press(model, 'k')
	assert.Equal(t, rowCount-1, model.mainCard().cursor)

	// wrap down from the last row to row 0.
	press(model, 'j')
	assert.Equal(t, 0, model.mainCard().cursor)

	// plain movement one row down.
	press(model, 'j')
	assert.Equal(t, 1, model.mainCard().cursor)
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
			model.mainCard().cursor = -1

			press(model, test.code)

			assert.Equal(t, test.wantCursor, model.mainCard().cursor)
			assert.Equal(t, model.mainCard().rows[test.wantCursor].Key, model.mainCard().cursorKey)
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

	assert.Equal(t, 0, model.mainCard().cursor)
}

func TestHandleMessageVerticallyEmptyFocusedCardIsNoOp(t *testing.T) {
	t.Parallel()

	// the main card over an empty catalog has no rows.
	model := newTestModel(t)
	press(model, 'j')
	press(model, 'k')
	assert.Equal(t, 0, model.mainCard().cursor)

	// the second card is empty when the selected artist has no albums (built manually here).
	emptyArtistModel := newTestModel(t)
	emptyArtistModel.catalog = &audio.Catalog{
		Artists: []*audio.ArtistEntry{{Key: "solo", Name: "solo"}},
	}
	emptyArtistModel.rebuildCards()
	emptyArtistModel.moveCursorHorizontally(1)

	press(emptyArtistModel, 'j')
	assert.Equal(t, -1, emptyArtistModel.secondCard().cursor)
}

func TestHandleMessageMainCursorChangeRebuildsSecondCard(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	firstArtistRows := model.secondCard().rows

	// refocus the main card, move onto artist b, while the second card's rows must be rebuilt for artist b.
	model.moveCursorHorizontally(-1)
	model.moveCursorVertically(1)

	assert.NotEqual(t, firstArtistRows, model.secondCard().rows)
	assert.Contains(t, model.secondCard().rows[0].Key, "artist b")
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

	assert.Equal(t, 0, model.secondCard().cursor)
	assert.Equal(t, model.secondCard().rows[0].Key, model.secondCard().cursorKey)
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
	assert.Equal(t, -1, model.secondCard().cursor)
	assert.Equal(t, "", model.secondCard().cursorKey)
}

func TestHandleMessageFocusMovesWithCursor(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	secondRenderBefore := model.secondCard().card.Render(30, 10)

	press(model, 'h')

	// after the horizontal move the second card renders unfocused (its border loses the focus styling).
	assert.NotEqual(
		t,
		secondRenderBefore,
		model.secondCard().card.Render(30, 10),
		"the second card must render unfocused after the move",
	)
}

func TestHandleMessageToggleExpansionOnAlbumRow(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	albumKey := model.secondCard().rows[0].Key
	collapsedRows := len(model.secondCard().rows)
	require.Equal(t, "+ "+model.catalog.Artists[0].Albums[0].Name, model.secondCard().rows[0].Text)

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.True(t, model.secondCard().expanded[albumKey])
	assert.Len(t, model.secondCard().rows, collapsedRows+3)
	assert.Equal(t, "- "+model.catalog.Artists[0].Albums[0].Name, model.secondCard().rows[0].Text)
	assert.Equal(t, albumKey, model.secondCard().cursorKey)
	// the cursor stays on the album row, not on the revealed children.
	assert.Equal(t, 0, model.secondCard().cursor)
}

func TestHandleMessageToggleExpansionOnChildRow(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	albumKey := model.secondCard().rows[0].Key
	model.toggleExpansion()

	// cursor onto the first child row, then toggle: the parent album collapses and the cursor lands on the album row.
	press(model, 'j')
	require.NotEqual(t, albumKey, model.secondCard().cursorKey)

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.False(t, model.secondCard().expanded[albumKey])
	assert.Equal(t, albumKey, model.secondCard().cursorKey)
	assert.Equal(t, 0, model.secondCard().cursor)
}

func TestHandleMessageToggleExpansionIsIndependentPerAlbum(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)

	// expand album x, then cursor onto album y's row and expand it. both stay expanded independently.
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})
	model.moveCursorVertically(len(model.secondCard().rows) - 1)
	require.Equal(
		t,
		"+ "+model.catalog.Artists[0].Albums[1].Name,
		model.secondCard().rows[model.secondCard().cursor].Text,
	)
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	firstAlbumKey := model.catalog.Artists[0].Albums[0].Key
	secondAlbumKey := model.catalog.Artists[0].Albums[1].Key
	assert.True(t, model.secondCard().expanded[firstAlbumKey])
	assert.True(t, model.secondCard().expanded[secondAlbumKey])

	// collapse album y: album x stays expanded.
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.True(t, model.secondCard().expanded[firstAlbumKey])
	assert.False(t, model.secondCard().expanded[secondAlbumKey])
}

func TestHandleMessageToggleExpansionTwiceIsIdempotent(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	before := model.secondCard().rows

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	after := model.secondCard().rows
	assert.Equal(t, before, after)
}

func TestHandleMessageToggleExpansionNoOps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup func(model *Model)
	}{
		{
			name: "on main card focus",
			setup: func(model *Model) {
				model.moveCursorHorizontally(-1)
			},
		},
		{
			name: "in album mode on second card",
			setup: func(model *Model) {
				model.moveCursorHorizontally(1)
				model.changeCardMode()
			},
		},
		{
			name: "with second card deselected",
			setup: func(model *Model) {
				model.moveCursorHorizontally(1)
				model.secondCard().cursor = -1
				model.secondCard().cursorKey = ""
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newPopulatedTestModel(t)
			test.setup(model)
			before := model.secondCard().rows

			model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

			assert.Equal(t, before, model.secondCard().rows)
		})
	}
}

func TestHandleMessageModeSwitchResetsExpansion(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.NotEmpty(t, model.secondCard().expanded)

	// artist mode -> album mode -> artist mode: the expansion map must be empty, not stale.
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyTab})
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyTab})

	assert.Empty(t, model.secondCard().expanded)
}

func TestHandleMessageVerticalOnChildRowsStaysInBounds(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	model.toggleExpansion()
	rowCount := len(model.secondCard().rows)
	require.Equal(t, 5, rowCount)

	// cursor onto the first child row, wrap down to the album row below, then wrap up across rows.
	press(model, 'j')
	assert.Equal(t, 1, model.secondCard().cursor)
	press(model, 'k')
	assert.Equal(t, 0, model.secondCard().cursor)

	// cursor on the last row, wrap down to row 0 and wrap up back to the last.
	model.moveCursorVertically(rowCount - 1)
	assert.Equal(t, rowCount-1, model.secondCard().cursor)
	press(model, 'j')
	assert.Equal(t, 0, model.secondCard().cursor)
	press(model, 'k')
	assert.Equal(t, rowCount-1, model.secondCard().cursor)
}

func TestChangeCardModeResetsSecondCardSelection(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	model.moveCursorVertically(1)
	require.Equal(t, 1, model.secondCard().cursor)

	model.changeCardMode()

	assert.Equal(t, -1, model.secondCard().cursor)
	assert.Equal(t, "", model.secondCard().cursorKey)
}

func TestChangeCardModeReseedsSecondCardCursorFromOldKey(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.moveCursorHorizontally(1)
	artistModeAlbumKey := model.secondCard().rows[1].Key
	model.moveCursorVertically(1)
	require.Equal(t, artistModeAlbumKey, model.secondCard().cursorKey)

	model.changeCardMode()

	// the album mode's rows are file paths, so the stale album key resolves nowhere and the cursor deselects.
	assert.Equal(t, -1, model.secondCard().cursor)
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
