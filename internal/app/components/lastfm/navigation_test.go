package lastfm

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/scrobble"
	"wired/internal/core/testutil"
)

func TestVisibleButtonsPerAuthState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		client      *scrobble.Client
		wantActions []actionButton
	}{
		{
			name:        "unauthenticated offers only the get-token button",
			client:      scrobble.New(),
			wantActions: []actionButton{authGetTokenAction},
		},
		{
			name:        "authenticating offers only the abort button",
			client:      newAuthenticatingClient(),
			wantActions: []actionButton{authAbortGetTokenAction},
		},
		{
			name:        "authenticated offers the get-token and clear-session buttons",
			client:      newAuthenticatedClient("kuma"),
			wantActions: []actionButton{authGetTokenAction, authClearSessionAction},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(testutil.DefaultKeyMap(t), test.client)

			gotActions := make([]actionButton, 0, len(test.wantActions))
			for _, visibleButton := range model.visibleButtons() {
				gotActions = append(gotActions, visibleButton.action)
			}

			assert.Equal(t, test.wantActions, gotActions)
		})
	}
}

func TestClampedCursorPosition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		client      *scrobble.Client
		cursor      int
		wantClamped int
	}{
		{
			name:        "authenticated cursor within range is untouched",
			client:      newAuthenticatedClient("kuma"),
			cursor:      1,
			wantClamped: 1,
		},
		{
			name:        "cursor past the last button clamps onto it",
			client:      newAuthenticatedClient("kuma"),
			cursor:      9,
			wantClamped: 1,
		},
		{
			name:        "cursor past a single button clamps onto it",
			client:      scrobble.New(),
			cursor:      4,
			wantClamped: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(testutil.DefaultKeyMap(t), test.client)
			model.cursorPosition = test.cursor

			assert.Equal(t, test.wantClamped, model.clampedCursorPosition())
		})
	}
}

func TestCurrentButton(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		client     *scrobble.Client
		cursor     int
		wantAction actionButton
	}{
		{
			name:       "authenticated first button",
			client:     newAuthenticatedClient("kuma"),
			cursor:     0,
			wantAction: authGetTokenAction,
		},
		{
			name:       "authenticated second button",
			client:     newAuthenticatedClient("kuma"),
			cursor:     1,
			wantAction: authClearSessionAction,
		},
		{
			name:       "authenticating single button",
			client:     newAuthenticatingClient(),
			cursor:     0,
			wantAction: authAbortGetTokenAction,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(testutil.DefaultKeyMap(t), test.client)
			model.cursorPosition = test.cursor

			assert.Equal(t, test.wantAction, model.currentButton().action)
		})
	}
}

func TestMoveCursorWraps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		client     *scrobble.Client
		setup      int
		delta      int
		wantCursor int
	}{
		{
			name:       "right advances over two buttons",
			client:     newAuthenticatedClient("kuma"),
			setup:      0,
			delta:      1,
			wantCursor: 1,
		},
		{
			name:       "right wraps from last to first",
			client:     newAuthenticatedClient("kuma"),
			setup:      1,
			delta:      1,
			wantCursor: 0,
		},
		{
			name:       "left wraps from first to last",
			client:     newAuthenticatedClient("kuma"),
			setup:      0,
			delta:      -1,
			wantCursor: 1,
		},
		{
			name:       "left on a single button stays put",
			client:     scrobble.New(),
			setup:      0,
			delta:      -1,
			wantCursor: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(testutil.DefaultKeyMap(t), test.client)
			model.cursorPosition = test.setup

			model.moveCursor(test.delta)

			assert.Equal(t, test.wantCursor, model.cursorPosition)
		})
	}
}

func TestHandleMessageMovesCursorAndWraps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		message    tea.KeyPressMsg
		setup      int
		wantCursor int
	}{
		{
			name:       "MoveRight advances from first button to last",
			message:    tea.KeyPressMsg{Code: 'l', Text: "l"},
			setup:      0,
			wantCursor: 1,
		},
		{
			name:       "MoveLeft wraps from first button to last",
			message:    tea.KeyPressMsg{Code: 'h', Text: "h"},
			setup:      0,
			wantCursor: 1,
		},
		{
			name:       "MoveRight wraps from last button to first",
			message:    tea.KeyPressMsg{Code: 'l', Text: "l"},
			setup:      1,
			wantCursor: 0,
		},
		{
			name:       "unmapped keys leave the cursor untouched",
			message:    tea.KeyPressMsg{Code: 'j', Text: "j"},
			setup:      1,
			wantCursor: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(testutil.DefaultKeyMap(t), newAuthenticatedClient("kuma"))
			model.cursorPosition = test.setup

			gotAction := model.HandleMessage(test.message)

			assert.Equal(t, action.NoAction{}, gotAction)
			assert.Equal(t, test.wantCursor, model.cursorPosition)
		})
	}
}

func TestHandleMessageSelectReturnsDialogActions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		client         *scrobble.Client
		setupCursor    int
		wantOpenDialog action.OpenConfirmDialogAction
	}{
		{
			name:        "Select on get-token opens its confirm dialog",
			client:      scrobble.New(),
			setupCursor: 0,
			wantOpenDialog: action.OpenConfirmDialogAction{
				Text:          getTokenDialogText,
				ConfirmLabel:  dialogConfirmLabel,
				CancelLabel:   dialogCancelLabel,
				ConfirmAction: action.LastfmAuthGetTokenAction{},
			},
		},
		{
			name:        "Select on abort opens its confirm dialog",
			client:      newAuthenticatingClient(),
			setupCursor: 0,
			wantOpenDialog: action.OpenConfirmDialogAction{
				Text:          cancelGetTokenDialogText,
				ConfirmLabel:  dialogConfirmLabel,
				CancelLabel:   dialogCancelLabel,
				ConfirmAction: action.LastfmAuthAbortGetTokenAction{},
			},
		},
		{
			name:        "Select on clear-session opens its confirm dialog",
			client:      newAuthenticatedClient("kuma"),
			setupCursor: 1,
			wantOpenDialog: action.OpenConfirmDialogAction{
				Text:          clearSessionDialogText,
				ConfirmLabel:  dialogConfirmLabel,
				CancelLabel:   dialogCancelLabel,
				ConfirmAction: action.LastfmAuthClearSessionAction{},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(testutil.DefaultKeyMap(t), test.client)
			model.cursorPosition = test.setupCursor

			gotAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

			require.IsType(t, action.OpenConfirmDialogAction{}, gotAction)
			assert.Equal(t, test.wantOpenDialog, gotAction)
		})
	}
}
