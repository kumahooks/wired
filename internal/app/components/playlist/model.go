// Package playlist implements the view responsible for enqueueing tracks and rendering the playlist queue.
package playlist

import (
	"strconv"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"wired/internal/app/action"
	"wired/internal/app/components/box"
	"wired/internal/app/components/card"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// New returns a Model rendering an initially empty queue. It spawns the goroutine that watches the track-end channel,
// publishing every naturally finished track's file path through publishTrackEnded.
func New(defaultKeyMap keymap.KeyMap, player *audio.Player, publishTrackEnded func(trackPath string)) *Model {
	model := &Model{
		playlistQueue:     []trackEntry{},
		playlistCard:      listCard{card: card.New(), cursor: -1},
		playMode:          PlayModeSequential,
		repeatMode:        RepeatModeAll,
		keyMap:            defaultKeyMap,
		style:             newStyle(theme.Default()),
		publishTrackEnded: publishTrackEnded,
	}

	model.playlistCard.card.SetBottomTexts(
		[]string{
			playModeLabel(model.playMode),
			repeatModeLabel(model.repeatMode),
			queueLabel(0),
		},
		box.RightToLeft,
	)
	model.playlistCard.card.SetColumnHeaders(queueColumnHeaders())
	model.playlistCard.card.SetColumnWidths(queueColumnWidthPercents())
	model.playlistCard.card.SetColumnConstraints(queueColumnConstraints())
	model.rebuildCard()

	go listenTrackEnded(model.publishTrackEnded, player.TrackEnded())

	return model
}

// Push appends a track to the end of the playlist queue.
func (model *Model) Push(audioFile audio.AudioFile) bool {
	accepted, _, _ := model.PushBatch([]audio.AudioFile{audioFile})
	return accepted == 1
}

// PushBatch appends every track to the end of the playlist queue and returns the first accepted track.
func (model *Model) PushBatch(
	audioFiles []audio.AudioFile,
) (accepted int, rejected int, firstAccepted audio.AudioFile) {
	queuedPaths := make(map[string]bool, len(model.playlistQueue))
	for _, trackEntry := range model.playlistQueue {
		queuedPaths[trackEntry.audioFile.Path] = true
	}

	for _, audioFile := range audioFiles {
		if queuedPaths[audioFile.Path] {
			rejected++
			continue
		}

		queuedPaths[audioFile.Path] = true
		model.playlistQueue = append(model.playlistQueue, trackEntry{audioFile: audioFile})
		model.queueVersion++

		if accepted == 0 {
			firstAccepted = audioFile
		}

		accepted++
	}

	if accepted > 0 {
		model.rebuildCard()
	}

	return accepted, rejected, firstAccepted
}

// ReplaceTrack swaps the queue entry at the given path with the refreshed audio file, preserving its position.
func (model *Model) ReplaceTrack(audioFile audio.AudioFile) {
	for index := range model.playlistQueue {
		if model.playlistQueue[index].audioFile.Path != audioFile.Path {
			continue
		}

		model.playlistQueue[index].audioFile = audioFile
		model.rebuildCard()

		return
	}
}

// QueuePaths returns the queue's file paths in play order.
func (model *Model) QueuePaths() []string {
	paths := make([]string, 0, len(model.playlistQueue))
	for _, trackEntry := range model.playlistQueue {
		paths = append(paths, trackEntry.audioFile.Path)
	}

	return paths
}

// RestoreQueue replaces the playlist queue with the given tracks and returns how many were accepted.
func (model *Model) RestoreQueue(audioFiles []audio.AudioFile) int {
	model.Clear()

	accepted, _, _ := model.PushBatch(audioFiles)
	return accepted
}

// PopUnderCursor pops the track under the queue card's cursor from the queue and returns its audio file.
func (model *Model) PopUnderCursor() (audio.AudioFile, bool) {
	playlistCard := &model.playlistCard
	if playlistCard.cursor < 0 || playlistCard.cursor >= len(model.playlistQueue) {
		return audio.AudioFile{}, false
	}

	poppedTrack := model.playlistQueue[playlistCard.cursor]
	model.playlistQueue = append(
		model.playlistQueue[:playlistCard.cursor],
		model.playlistQueue[playlistCard.cursor+1:]...,
	)
	model.queueVersion++

	playlistCard.cursor = min(playlistCard.cursor, len(model.playlistQueue)-1)
	playlistCard.cursorKey = rowKeyAt(model.buildRows(), playlistCard.cursor)
	model.rebuildCard()

	return poppedTrack.audioFile, true
}

// SelectedTrackPath returns the file path under the queue card's cursor.
func (model *Model) SelectedTrackPath() (string, bool) {
	playlistCard := &model.playlistCard
	if playlistCard.cursor < 0 || playlistCard.cursor >= len(model.playlistQueue) {
		return "", false
	}

	return model.playlistQueue[playlistCard.cursor].audioFile.Path, true
}

// FirstTrackPath returns the queue head's file path, or false when the queue is empty.
func (model *Model) FirstTrackPath() (string, bool) {
	if len(model.playlistQueue) == 0 {
		return "", false
	}

	return model.playlistQueue[0].audioFile.Path, true
}

// QueueLength returns how many tracks the queue holds.
func (model *Model) QueueLength() int {
	return len(model.playlistQueue)
}

// PlayMode returns the queue's current play mode.
func (model *Model) PlayMode() playMode {
	return model.playMode
}

// RepeatMode returns the queue's current repeat mode.
func (model *Model) RepeatMode() repeatMode {
	return model.repeatMode
}

// PlayModeKey returns the queue's play mode as its stable persisted key.
func (model *Model) PlayModeKey() string {
	switch model.playMode {
	case PlayModeShuffle:
		return playModeShuffleKey
	case PlayModeSingle:
		return playModeSingleKey
	default:
		return playModeSequentialKey
	}
}

// RepeatModeKey returns the queue's repeat mode as its stable persisted key.
func (model *Model) RepeatModeKey() string {
	if model.repeatMode == RepeatModeAll {
		return repeatModeAllKey
	}

	return repeatModeOffKey
}

// RestoreModes applies the persisted play and repeat mode keys. Unknown keys keep the current mode.
func (model *Model) RestoreModes(playModeKey string, repeatModeKey string) {
	switch playModeKey {
	case playModeShuffleKey:
		model.playMode = PlayModeShuffle
	case playModeSingleKey:
		model.playMode = PlayModeSingle
	case playModeSequentialKey:
		model.playMode = PlayModeSequential
	}

	switch repeatModeKey {
	case repeatModeAllKey:
		model.repeatMode = RepeatModeAll
	case repeatModeOffKey:
		model.repeatMode = RepeatModeOff
	}

	model.rebuildCard()
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
	model.playlistCard.card.ApplyTheme(resolvedTheme)
	model.rebuildCard()
}

// ApplyKeyMap stores the keymap used to navigate the queue card.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// HandleMessage handles keyboard navigation for the queue card.
func (model *Model) HandleMessage(message tea.Msg) action.Action {
	keyPress, ok := message.(tea.KeyPressMsg)
	if !ok {
		return action.NoAction{}
	}

	switch {
	case key.Matches(keyPress, model.keyMap.ChangeMode):
		model.CyclePlayMode()
	case key.Matches(keyPress, model.keyMap.MoveUp):
		model.moveCursorVertically(-1)
	case key.Matches(keyPress, model.keyMap.MoveDown):
		model.moveCursorVertically(1)
	case key.Matches(keyPress, model.keyMap.PlayPause):
		return action.PlayOrPauseAction{}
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
	playlistCard.card.SetEmptyText(emptyQueueHint)
	playlistCard.card.SetBottomTexts(
		[]string{
			playModeLabel(model.playMode),
			repeatModeLabel(model.repeatMode),
			queueLabel(len(model.playlistQueue)),
		},
		box.RightToLeft,
	)
}

// buildRows builds the queue card's rows from the playlist queue, one row per track.
func (model *Model) buildRows() []card.Row {
	playingPath, _ := model.PlayingTrackPath()

	rows := make([]card.Row, 0, len(model.playlistQueue))
	playingStyle := model.style.playingTrackRow
	for index, trackEntry := range model.playlistQueue {
		indexText := strconv.Itoa(index)
		var rowStyle *lipgloss.Style

		isPlaying := trackEntry.audioFile.Path == playingPath
		if isPlaying {
			indexText = playingTrackGlyph
			rowStyle = &playingStyle
		}

		rows = append(rows, card.Row{
			Columns:     trackCells(&trackEntry.audioFile, indexText),
			Key:         trackEntry.audioFile.Path,
			VisualStyle: rowStyle,
		})
	}

	return rows
}

// queueColumnHeaders returns the queue card's column header labels, in render order.
func queueColumnHeaders() []string {
	headers := make([]string, 0, len(queueColumns))
	for _, queueColumn := range queueColumns {
		headers = append(headers, queueColumn.header)
	}

	return headers
}

// queueColumnWidthPercents returns each queue card column's width percent, in render order.
func queueColumnWidthPercents() []int {
	percents := make([]int, 0, len(queueColumns))
	for _, queueColumn := range queueColumns {
		percents = append(percents, queueColumn.widthPercent)
	}

	return percents
}

// queueColumnConstraints returns each queue card column's cap and overflow behavior, in render order.
func queueColumnConstraints() []card.ColumnConstraint {
	constraints := make([]card.ColumnConstraint, 0, len(queueColumns))
	for _, queueColumn := range queueColumns {
		constraints = append(constraints, card.ColumnConstraint{
			MaxWidth:        queueColumn.maxWidth,
			AbsorbsOverflow: queueColumn.absorbsOverflow,
		})
	}

	return constraints
}

// listenTrackEnded publishes every naturally finished track's file path to the playlist's track-end subscriber.
func listenTrackEnded(publishTrackEnded func(trackPath string), trackEnded <-chan string) {
	for trackPath := range trackEnded {
		publishTrackEnded(trackPath)
	}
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

// playModeLabel returns the queue card's bottom border label with the current play mode label.
func playModeLabel(mode playMode) string {
	switch mode {
	case PlayModeShuffle:
		return shuffleModeLabel
	case PlayModeSingle:
		return singleModeLabel
	default:
		return sequentialModeLabel
	}
}

// repeatModeLabel returns the queue card's bottom border label with the current repeat mode label.
func repeatModeLabel(mode repeatMode) string {
	switch mode {
	case RepeatModeAll:
		return repeatAllModeLabel
	default:
		return repeatOffModeLabel
	}
}

// queueLabel returns the queue card's bottom border label carrying the queued track count.
func queueLabel(trackCount int) string {
	return "queue · " + strconv.Itoa(trackCount) + " tracks"
}
