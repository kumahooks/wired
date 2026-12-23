package logs

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/app/action"
	"wired/internal/core/logging"
	"wired/internal/core/testutil"
)

// newTestModel returns a model with the default keymap and its backing logger.
func newTestModel(t *testing.T) (*Model, *logging.Logger) {
	t.Helper()

	logger := logging.New()
	return New(testutil.DefaultKeyMap(t), logger), logger
}

// appendTestLogs appends count info logs with deterministic messages.
func appendTestLogs(logger *logging.Logger, count int) {
	for index := range count {
		logger.Append(logging.LevelInfo, "", fmt.Sprintf("entry-%d", index))
	}
}

func TestNewDefaults(t *testing.T) {
	t.Parallel()

	model, _ := newTestModel(t)

	assert.Empty(t, model.rows, "New must start with no rows for an empty logger")
	assert.Equal(t, -1, model.cursor, "an empty log view must have no selected row")
	assert.True(t, model.followTail, "New must follow the tail")
}

func TestOpenSelectsNewestLog(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 3)

	model.Open()

	assert.Len(t, model.rows, 3)
	assert.Equal(t, 2, model.cursor, "Open must move the cursor to the newest row")
	assert.True(t, model.followTail)
}

func TestOpenSelectsNewestLogWhenLoggerUnchanged(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 3)
	model.Open()
	model.moveCursorVertically(-1)
	assert.Equal(t, 1, model.cursor)
	assert.False(t, model.followTail)

	model.Open()

	assert.Equal(t, 2, model.cursor, "Open must move the cursor to the newest row even when no log was appended")
	assert.True(t, model.followTail)
}

func TestApplyThemeRestylesRowsWhenLoggerUnchanged(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 1)
	model.Open()
	previousStyle := model.rows[0].VisualStyle

	customTheme := testutil.CustomTheme()
	model.ApplyTheme(customTheme)

	wantStyle := newStyle(customTheme).logRowStyle(logging.LevelInfo)
	assert.NotSame(t, previousStyle, model.rows[0].VisualStyle, "ApplyTheme must rebuild existing row styles")
	assert.Equal(t, *wantStyle, *model.rows[0].VisualStyle)
}

func TestRefreshFollowsTailWhileOnNewestRow(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 2)
	model.Open()

	logger.Append(logging.LevelWarning, "", "late entry")
	model.Refresh()

	assert.Len(t, model.rows, 3)
	assert.Equal(t, 2, model.cursor, "the cursor must follow the tail when it was already there")
	assert.Contains(t, model.rows[2].Text, "late entry")
}

func TestRefreshSkipsUnchangedLogger(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 1)
	model.Open()
	unchangedRows := model.rows
	firstRowPointer := &unchangedRows[0]

	model.Refresh()

	assert.Same(t, firstRowPointer, &model.rows[0], "refresh must skip when the logger bounds did not change")
}

func TestRefreshKeepsSelectionAfterRingEviction(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	for index := 0; ; index++ {
		logger.Append(logging.LevelInfo, "", fmt.Sprintf("entry-%d", index))
		oldest, _ := logger.Bounds()
		if oldest > 0 {
			break
		}
	}
	model.Open()
	model.moveCursorVertically(-1)
	selectedKey := model.cursorKey
	selectedText := model.rows[model.cursor].Text

	logger.Append(logging.LevelInfo, "", "late entry")
	model.Refresh()

	assert.Equal(t, selectedKey, model.cursorKey, "selection must survive oldest entry eviction")
	assert.Equal(t, selectedText, model.rows[model.cursor].Text)
}

func TestRefreshKeepsSelectionWhenNotFollowingTail(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 3)
	model.Open()
	model.moveCursorVertically(-1)
	selectedKey := model.cursorKey

	logger.Append(logging.LevelWarning, "", "late entry")
	model.Refresh()

	assert.Equal(t, selectedKey, model.cursorKey, "a scrolled cursor must stay on its selected log")
	assert.Equal(t, 1, model.cursor)
	assert.False(t, model.followTail)
}

func TestMoveCursorVerticallyWraps(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 3)
	model.Open()

	model.moveCursorVertically(1)
	assert.Equal(t, 0, model.cursor, "moving down from the tail must wrap to the head")

	model.moveCursorVertically(-1)
	assert.Equal(t, 2, model.cursor, "moving up from the head must wrap to the tail")
}

func TestMoveCursorVerticallyOnEmptyLogsDoesNothing(t *testing.T) {
	t.Parallel()

	model, _ := newTestModel(t)

	model.moveCursorVertically(1)
	assert.Equal(t, -1, model.cursor)
}

func TestHandleMessageNavigatesWithLettersAndArrows(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 3)
	model.Open()

	model.HandleMessage(tea.KeyPressMsg{Code: 'k', Text: "k"})
	assert.Equal(t, 1, model.cursor, "k must move the cursor up one row")

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyUp})
	assert.Equal(t, 0, model.cursor, "the up arrow must move the cursor up one row")

	model.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"})
	assert.Equal(t, 1, model.cursor, "j must move the cursor down one row")

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyDown})
	assert.Equal(t, 2, model.cursor, "the down arrow must move the cursor down one row")
	assert.True(t, model.followTail, "landing on the newest row must resume following the tail")
}

func TestHandleMessageIgnoresNonKeyMessages(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendTestLogs(logger, 1)
	model.Open()

	assert.Equal(t, action.NoAction{}, model.HandleMessage(tea.WindowSizeMsg{Width: 80, Height: 24}))
	assert.Equal(t, 0, model.cursor)
}
