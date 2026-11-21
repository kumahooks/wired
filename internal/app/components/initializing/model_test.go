package initializing

import (
	"strconv"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/keymap"
	"wired/internal/core/testutil"
)

func defaultKeyMap(t *testing.T) keymap.KeyMap {
	t.Helper()

	return testutil.DefaultKeyMap(t)
}

func TestNewSeedsDefaults(t *testing.T) {
	t.Parallel()

	keyMap := defaultKeyMap(t)
	model := New(keyMap)

	assert.Equal(t, modeLoading, model.mode)
	assert.Equal(t, 0, model.cursorPosition)
	assert.Equal(t, keyMap, model.keyMap)

	wantStyle := newStyle(testutil.DefaultTheme())
	assert.Equal(t, wantStyle, model.style)
}

func TestApplyThemeRebuildsStyle(t *testing.T) {
	t.Parallel()

	model := New(defaultKeyMap(t))

	customTheme := testutil.CustomTheme()

	model.ApplyTheme(customTheme)

	wantStyle := newStyle(customTheme)
	assert.Equal(t, wantStyle, model.style)
}

func TestAppendLog(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		line    string
		logType LogType
	}{
		{name: "normal line", line: "config loaded successfully", logType: LogNormal},
		{name: "error line", line: "theme.surface must be a hex color", logType: LogError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(defaultKeyMap(t))
			model.AppendLog(test.line, test.logType)

			assert.Equal(t, 1, model.logCount)
			require.Len(t, model.logLines, 1)

			wantText := "[1] " + test.line
			assert.Equal(t, wantText, model.logLines[0].text)
			assert.Equal(t, test.logType, model.logLines[0].logType)
		})
	}
}

func TestAppendLogAccumulatesInOrder(t *testing.T) {
	t.Parallel()

	model := New(defaultKeyMap(t))

	lines := []struct {
		text    string
		logType LogType
	}{
		{"first", LogNormal},
		{"second", LogError},
		{"third", LogNormal},
	}

	for _, line := range lines {
		model.AppendLog(line.text, line.logType)
	}

	assert.Equal(t, len(lines), model.logCount)
	require.Len(t, model.logLines, len(lines))

	for index, line := range lines {
		wantText := "[" + strconv.Itoa(index+1) + "] " + line.text
		assert.Equal(t, wantText, model.logLines[index].text)
		assert.Equal(t, line.logType, model.logLines[index].logType)
	}
}

func TestAppendLogAnchorsScrollOffset(t *testing.T) {
	t.Parallel()

	model := New(defaultKeyMap(t))
	for range maxVisibleLogLines + 2 {
		model.AppendLog("line", LogNormal)
	}

	model.moveLogScroll(2)
	wantScrollOffset := 2
	assert.Equal(t, wantScrollOffset, model.scrollOffset)

	model.AppendLog("late line", LogNormal)

	// The offset grows with the buffer so the visible window stays anchored on the same lines.
	wantScrollOffset = 3
	assert.Equal(t, wantScrollOffset, model.scrollOffset)
}

func TestVisibleButtons(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		mode      initMode
		wantOrder []actionButton
	}{
		{name: "loading shows proceed and open config", mode: modeLoading, wantOrder: []actionButton{proceedAction, openConfigDirectoryAction}},
		{
			name:      "config error shows reload, open config, and proceed",
			mode:      modeConfigError,
			wantOrder: []actionButton{reloadConfigAction, openConfigDirectoryAction, proceedAction},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(defaultKeyMap(t))
			model.mode = test.mode

			visibleButtons := model.visibleButtons()
			gotOrder := make([]actionButton, 0, len(visibleButtons))
			for _, visibleButton := range visibleButtons {
				gotOrder = append(gotOrder, visibleButton.action)
			}

			assert.Equal(t, test.wantOrder, gotOrder)
		})
	}
}

func TestSetConfigError(t *testing.T) {
	t.Parallel()

	model := New(defaultKeyMap(t))
	model.SetConfigError()

	assert.Equal(t, modeConfigError, model.Mode())
	assert.Equal(t, 0, model.cursorPosition, "cursor should land on the first visible button (reload)")
}

func TestHandleMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		message       tea.Msg
		setupMode     initMode
		setupCursor   int
		wantAction    action.Action
		wantCursor    int
		wantCursorSet bool
	}{
		{
			name:        "non-keypress returns NoAction",
			message:     tea.WindowSizeMsg{},
			setupMode:   modeConfigError,
			setupCursor: 1,
			wantAction:  action.NoAction{},
		},
		{
			name:          "MoveLeft wraps from reload to proceed in config error",
			message:       tea.KeyPressMsg{Code: 'h', Text: "h"},
			setupMode:     modeConfigError,
			setupCursor:   0,
			wantAction:    action.NoAction{},
			wantCursor:    2,
			wantCursorSet: true,
		},
		{
			name:          "MoveRight advances from reload to open config in config error",
			message:       tea.KeyPressMsg{Code: 'l', Text: "l"},
			setupMode:     modeConfigError,
			setupCursor:   0,
			wantAction:    action.NoAction{},
			wantCursor:    1,
			wantCursorSet: true,
		},
		{
			name:          "MoveRight advances from open config to proceed in config error",
			message:       tea.KeyPressMsg{Code: 'l', Text: "l"},
			setupMode:     modeConfigError,
			setupCursor:   1,
			wantAction:    action.NoAction{},
			wantCursor:    2,
			wantCursorSet: true,
		},
		{
			name:          "MoveRight wraps from proceed to reload in config error",
			message:       tea.KeyPressMsg{Code: 'l', Text: "l"},
			setupMode:     modeConfigError,
			setupCursor:   2,
			wantAction:    action.NoAction{},
			wantCursor:    0,
			wantCursorSet: true,
		},
		{
			name:          "MoveLeft wraps from proceed to open config in loading",
			message:       tea.KeyPressMsg{Code: 'h', Text: "h"},
			setupMode:     modeLoading,
			setupCursor:   0,
			wantAction:    action.NoAction{},
			wantCursor:    1,
			wantCursorSet: true,
		},
		{
			name:          "MoveRight advances from proceed to open config in loading",
			message:       tea.KeyPressMsg{Code: 'l', Text: "l"},
			setupMode:     modeLoading,
			setupCursor:   0,
			wantAction:    action.NoAction{},
			wantCursor:    1,
			wantCursorSet: true,
		},
		{
			name:        "Select on reload returns ReloadConfigFromInitAction",
			message:     tea.KeyPressMsg{Code: tea.KeyEnter},
			setupMode:   modeConfigError,
			setupCursor: 0,
			wantAction:  action.ReloadConfigFromInitAction{},
		},
		{
			name:        "Select on open config returns OpenConfigDirectoryAction",
			message:     tea.KeyPressMsg{Code: tea.KeyEnter},
			setupMode:   modeConfigError,
			setupCursor: 1,
			wantAction:  action.OpenConfigDirectoryAction{},
		},
		{
			name:        "Select on proceed returns ProceedFromInitAction",
			message:     tea.KeyPressMsg{Code: tea.KeyEnter},
			setupMode:   modeConfigError,
			setupCursor: 2,
			wantAction:  action.ProceedFromInitAction{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(defaultKeyMap(t))
			model.mode = test.setupMode
			model.cursorPosition = test.setupCursor

			gotAction := model.HandleMessage(test.message)

			assert.Equal(t, test.wantAction, gotAction)

			if test.wantCursorSet {
				assert.Equal(t, test.wantCursor, model.cursorPosition)
			}
		})
	}
}
