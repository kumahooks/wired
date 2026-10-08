package lastfm

import (
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/scrobble"
	"wired/internal/core/testutil"
)

// newAuthenticatedClient builds a client holding the given account's session.
func newAuthenticatedClient(username string) *scrobble.Client {
	client := scrobble.New()
	client.SetSession("session-key", username)

	return client
}

// newAuthenticatingClient builds a client in the middle of an authentication.
func newAuthenticatingClient() *scrobble.Client {
	client := scrobble.New()
	client.SetAuthenticatingStatus(true)

	return client
}

func TestNewSeedsDefaults(t *testing.T) {
	t.Parallel()

	keyMap := testutil.DefaultKeyMap(t)
	scrobbleClient := scrobble.New()

	model := New(keyMap, scrobbleClient)

	assert.Equal(t, scrobbleClient, model.scrobbleClient)
	assert.Equal(t, keyMap, model.keyMap)
	assert.Zero(t, model.cursorPosition)

	wantStyle := newStyle(testutil.DefaultTheme())
	assert.Equal(t, wantStyle, model.style)
	assert.Equal(t, wantStyle.muted, model.spinner.Style)
}

func TestApplyThemeRebuildsStyle(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	customTheme := testutil.CustomTheme()

	model.ApplyTheme(customTheme)

	wantStyle := newStyle(customTheme)
	assert.Equal(t, wantStyle, model.style)
	assert.Equal(t, wantStyle.muted, model.spinner.Style)
}

func TestApplyKeyMapStoresKeyMap(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	replacementKeyMap := testutil.DefaultKeyMap(t)

	model.ApplyKeyMap(replacementKeyMap)
	assert.Equal(t, replacementKeyMap, model.keyMap)
}

func TestOpenResetsButtonCursor(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatedClient("kuma"))
	model.cursorPosition = 1

	model.Open()

	assert.Zero(t, model.cursorPosition, "Open must place the button cursor at the first button")
}

func TestHandleMessageNonKeyPressIsIgnored(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatedClient("kuma"))

	gotAction := model.HandleMessage(tea.WindowSizeMsg{})
	assert.Equal(t, action.NoAction{}, gotAction)
}

func TestUpdateSpinnerIgnoresTickWhenNotAuthenticating(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	tick := model.spinner.Tick()
	assert.Nil(t, model.UpdateSpinner(tick.(spinner.TickMsg)))
}

func TestUpdateSpinnerAdvancesWhenAuthenticating(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatingClient())

	beforeFrame := model.spinner.View()

	command := model.UpdateSpinner(model.spinner.Tick().(spinner.TickMsg))

	require.NotNil(t, command)
	assert.NotEqual(t, beforeFrame, model.spinner.View())
}
