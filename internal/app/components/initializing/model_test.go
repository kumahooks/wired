package initializing

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/app/action"
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
	"wired/internal/core/testutil"
)

func defaultKeyMap(t *testing.T) keymap.KeyMap {
	t.Helper()

	return testutil.DefaultKeyMap(t)
}

func newTestModel(t *testing.T) (*Model, *logging.Logger) {
	t.Helper()

	logger := logging.New()

	return New(defaultKeyMap(t), logger), logger
}

func TestNewSeedsDefaults(t *testing.T) {
	t.Parallel()

	keyMap := defaultKeyMap(t)
	logger := logging.New()
	model := New(keyMap, logger)

	assert.Equal(t, modeLoading, model.mode)
	assert.Equal(t, 0, model.cursorPosition)
	assert.Equal(t, keyMap, model.keyMap)
	assert.Same(t, logger, model.logger)
	assert.True(t, model.followTail)

	wantStyle := newStyle(testutil.DefaultTheme())
	assert.Equal(t, wantStyle, model.style)
}

func TestApplyThemeRebuildsStyle(t *testing.T) {
	t.Parallel()

	model, _ := newTestModel(t)

	customTheme := testutil.CustomTheme()

	model.ApplyTheme(customTheme)

	wantStyle := newStyle(customTheme)
	assert.Equal(t, wantStyle, model.style)
}

func TestVisibleButtons(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		mode      initMode
		wantOrder []actionButton
	}{
		{
			name:      "loading shows proceed and open config",
			mode:      modeLoading,
			wantOrder: []actionButton{proceedAction, openConfigDirectoryAction},
		},
		{
			name:      "config error shows reload, open config, and proceed",
			mode:      modeConfigError,
			wantOrder: []actionButton{reloadConfigAction, openConfigDirectoryAction, proceedAction},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model, _ := newTestModel(t)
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

	model, _ := newTestModel(t)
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

			model, _ := newTestModel(t)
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
