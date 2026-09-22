// Package playlist implements the view responsible for enqueueing tracks and rendering the playlist queue.
package playlist

import (
	"strconv"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/app/components/card"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// New returns a Model rendering an empty queue.
func New(defaultKeyMap keymap.KeyMap) *Model {
	model := &Model{
		playlistQueue: []trackEntry{},
		isPlaying:     false,
		playlistCard:  listCard{card: card.New(), cursor: -1},
		keyMap:        defaultKeyMap,
		style:         newStyle(theme.Default()),
	}

	model.playlistCard.card.SetBottomTexts([]string{queueLabel(0)}, card.RightToLeft)
	model.rebuildCard()

	return model
}

// Push appends a track to the end of the playlist queue.
func (model *Model) Push(audioFile audio.AudioFile, libraryIndex int) {
	model.playlistQueue = append(model.playlistQueue, trackEntry{indexInLibrary: libraryIndex, audioFile: audioFile})
	model.rebuildCard()
}

// Pop removes and returns the track at the head of the queue. An empty queue returns false and leaves the model untouched.
func (model *Model) Pop() (trackEntry, bool) {
	if len(model.playlistQueue) == 0 {
		return trackEntry{}, false
	}

	firstElement := model.playlistQueue[0]
	model.playlistQueue = model.playlistQueue[1:]

	model.rebuildCard()
	return firstElement, true
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
	model.playlistCard.card.ApplyTheme(resolvedTheme)
}

// ApplyKeyMap stores the keymap used to navigate the queue card.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// HandleMessage handles keyboard navigation and actions for the queue card.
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
	}

	return action.NoAction{}
}

// rebuildCard rebuilds the queue card's logical rows from the playlist queue, resolves the card's cursor against the rows
// it built, and pushes both into the card model for rendering.
func (model *Model) rebuildCard() {
	playlistCard := &model.playlistCard
	playlistCard.rows = model.buildRows()
	playlistCard.cursor = resolveCursorByKey(playlistCard.cursorKey, playlistCard.rows)
	if playlistCard.cursor < 0 && len(playlistCard.rows) > 0 {
		// the cursor always owns a selection when rows exist, so it seeds onto the first row after an unresolved key.
		playlistCard.cursor = 0
	}
	playlistCard.cursorKey = rowKeyAt(playlistCard.rows, playlistCard.cursor)

	playlistCard.card.SetRows(playlistCard.rows)
	playlistCard.card.SetFocusedRow(playlistCard.cursor)
	playlistCard.card.SetFocused(true)
	playlistCard.card.SetAlwaysRenderCursor(true)
	playlistCard.card.SetBottomTexts([]string{queueLabel(len(model.playlistQueue))}, card.RightToLeft)
}

// buildRows builds the queue card's rows from the playlist queue.
func (model *Model) buildRows() []card.Row {
	rows := make([]card.Row, 0, len(model.playlistQueue))
	for _, trackEntry := range model.playlistQueue {
		rows = append(rows, card.Row{Text: rowTitle(trackEntry.audioFile), Key: trackEntry.audioFile.Path})
	}

	return rows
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

// queueLabel returns the queue card's bottom border label carrying the queued track count.
func queueLabel(trackCount int) string {
	return "queue · " + strconv.Itoa(trackCount) + " tracks"
}

// rowTitle returns the track's display title, falling back to its path when the title metatag is empty.
func rowTitle(file audio.AudioFile) string {
	if file.Title == "" {
		return file.Path
	}

	return file.Title
}
