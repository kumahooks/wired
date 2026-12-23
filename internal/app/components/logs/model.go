// Package logs implements the view responsible for rendering the centralized log service's logs.
package logs

import (
	"strconv"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/app/components/card"
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
	"wired/internal/core/theme"
)

// New returns a Model rendering the logger's logs, starting at the newest row.
func New(defaultKeyMap keymap.KeyMap, logger *logging.Logger) *Model {
	model := &Model{
		logger:     logger,
		card:       card.New(),
		cursor:     -1,
		followTail: true,
		keyMap:     defaultKeyMap,
		style:      newStyle(theme.Default()),
	}

	model.card.SetEmptyText(emptyLogsHint)
	model.card.SetFocused(true)
	model.refresh(false)

	return model
}

// Open refreshes the log rows and moves the cursor to the newest log.
func (model *Model) Open() {
	model.followTail = true
	model.refresh(true)
}

// Refresh pulls a fresh snapshot from the logger, keeping the cursor on the selected row unless it is following the tail.
func (model *Model) Refresh() {
	model.refresh(false)
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
	model.card.ApplyTheme(resolvedTheme)
	model.refresh(true)
}

// ApplyKeyMap stores the keymap used to navigate the log rows.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// HandleMessage handles keyboard navigation for the log rows.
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

// refresh rebuilds the card's logical rows from the logger and resolves the cursor against them.
func (model *Model) refresh(forceRebuild bool) {
	_, next := model.logger.Bounds()
	if !forceRebuild && model.hasSnapshot && next == model.loggerNext {
		return
	}

	entries := model.logger.Logs()
	rows := make([]card.Row, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, card.Row{
			Text:        logging.FormatLine(entry),
			Key:         logKey(entry),
			VisualStyle: model.style.logRowStyle(entry.Level),
		})
	}
	model.rows = rows
	model.loggerNext = next
	model.hasSnapshot = true

	if len(rows) == 0 {
		model.cursor = -1
	} else if model.followTail {
		model.cursor = len(rows) - 1
	} else {
		resolvedCursor := resolveCursorByKey(model.cursorKey, rows)
		if resolvedCursor < 0 {
			resolvedCursor = min(max(model.cursor, 0), len(rows)-1)
		}

		model.cursor = resolvedCursor
	}

	model.cursorKey = rowKeyAt(model.rows, model.cursor)

	model.card.SetRows(model.rows)
	model.card.SetFocusedRow(model.cursor)
}

// logKey returns the stable row key of a log entry.
func logKey(log logging.Log) string {
	return strconv.FormatUint(log.Sequence, 10)
}

// resolveCursorByKey resolves a cursor that must land on the row carrying cursorKey.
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
