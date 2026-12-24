package ui

import (
	"context"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/appstate"
	"wired/internal/core/audio"
	"wired/internal/core/config"
	"wired/internal/core/logging"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/scrobble"
	"wired/internal/core/testutil"
	"wired/internal/core/vault"
)

// newTestAppStateStore returns an application state store isolated in the test's temporary directory.
func newTestAppStateStore(t *testing.T) *appstate.Store {
	t.Helper()

	return appstate.NewAt(filepath.Join(t.TempDir(), "state.json"))
}

// newTestMusicBrainzClient returns a MusicBrainz client configured from the test config's metatag settings.
func newTestMusicBrainzClient(configValue config.Config) *musicbrainzapi.Client {
	client := musicbrainzapi.New(nil)
	client.Configure(
		configValue.Metatag.MusicBrainzURL,
		configValue.Metatag.MusicBrainzMirrorURL,
		configValue.Metatag.MusicBrainzMirrorToken,
	)

	return client
}

// newTestUI builds a *UIModel with the default keymap, default theme, and a *config.Config populated from Defaults, then
// applies a fixed WindowSizeMsg so dimensions are deterministic.
func newTestUI(t *testing.T) *UIModel {
	t.Helper()

	configValue := config.Defaults()
	audioLibrary := audio.NewLibrary()

	model, err := New(
		context.Background(),
		logging.New(),
		testutil.DefaultKeyMap(t),
		&configValue,
		audioLibrary,
		&audio.Player{},
		scrobble.New(),
		newTestMusicBrainzClient(configValue),
		vault.New(),
		newTestAppStateStore(t),
		func(tea.Msg) {},
	)
	require.NoError(t, err)

	updatedModel, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	gotModel, ok := updatedModel.(*UIModel)
	require.True(t, ok, "Update(WindowSizeMsg) returned %T, want *UIModel", updatedModel)

	return gotModel
}

func TestNewSeedsDefaults(t *testing.T) {
	t.Parallel()

	configValue := config.Defaults()
	keyMap := testutil.DefaultKeyMap(t)
	audioLibrary := audio.NewLibrary()

	model, err := New(
		context.Background(),
		logging.New(),
		keyMap,
		&configValue,
		audioLibrary,
		&audio.Player{},
		scrobble.New(),
		newTestMusicBrainzClient(configValue),
		vault.New(),
		newTestAppStateStore(t),
		func(tea.Msg) {},
	)
	require.NoError(t, err)
	require.NotNil(t, model)

	assert.Equal(t, uiBootstrapping, model.state)
	assert.Equal(t, testutil.DefaultTheme(), model.theme)
	require.NotNil(t, model.initializationModel, "initializationModel is nil, want a non-nil *initializing.Model")
	require.NotNil(t, model.onboardingModel, "onboardingModel is nil, want a non-nil *onboarding.Model")
	assert.Equal(t, &configValue, model.config, "config pointer mismatch")
	assert.Equal(t, keyMap, model.keyMap)
}

func TestInitReturnsNonNilCmd(t *testing.T) {
	t.Parallel()

	configValue := config.Defaults()
	model, err := New(
		context.Background(),
		logging.New(),
		testutil.DefaultKeyMap(t),
		&configValue,
		audio.NewLibrary(),
		&audio.Player{},
		scrobble.New(),
		newTestMusicBrainzClient(configValue),
		vault.New(),
		newTestAppStateStore(t),
		func(tea.Msg) {},
	)
	require.NoError(t, err)

	// Init returns the config load, while the vault probe chains off the config load.
	command := model.Init()
	require.NotNil(t, command, "Init() returned nil cmd, want a non-nil tea.Cmd")
}

func TestNewTestUIAppliesWindowSize(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	assert.Equal(t, 80, model.windowWidth)
	assert.Equal(t, 24, model.windowHeight)
	assert.Equal(t, uiBootstrapping, model.state)
	require.NotNil(t, model.initializationModel, "initializationModel is nil after newTestUI")
}

func TestBindingsForState(t *testing.T) {
	t.Parallel()

	// View switching is a global keybind (1/2), not a whichkey action, so the whichkey bindings carry the view actions
	// plus reload config for the view states.
	tests := []struct {
		name             string
		state            uiState
		wantReloadConfig bool
	}{
		{
			name:             "bootstrapping has no bindings",
			state:            uiBootstrapping,
			wantReloadConfig: false,
		},
		{
			name:             "initializing has no bindings",
			state:            uiInitializing,
			wantReloadConfig: false,
		},
		{
			name:             "library has reload config",
			state:            uiLibrary,
			wantReloadConfig: true,
		},
		{
			name:             "playlist has reload config",
			state:            uiPlaylist,
			wantReloadConfig: true,
		},
		{
			name:             "logs has reload config",
			state:            uiLogs,
			wantReloadConfig: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			configValue := config.Defaults()
			model, err := New(
				context.Background(),
				logging.New(),
				testutil.DefaultKeyMap(t),
				&configValue,
				audio.NewLibrary(),
				&audio.Player{},
				scrobble.New(),
				newTestMusicBrainzClient(configValue),
				vault.New(),
				newTestAppStateStore(t),
				func(tea.Msg) {},
			)
			require.NoError(t, err)

			bindings := model.commandBindingsFor(test.state)

			var gotReloadConfig bool
			for _, binding := range bindings {
				switch binding.Action.(type) {
				case action.ReloadConfigAction:
					gotReloadConfig = true
				}
			}

			assert.Equal(t, test.wantReloadConfig, gotReloadConfig, "reload config binding presence mismatch")
		})
	}
}

func TestSetStateRefreshesWhichKeyBindings(t *testing.T) {
	t.Parallel()

	configValue := config.Defaults()
	model, err := New(
		context.Background(),
		logging.New(),
		testutil.DefaultKeyMap(t),
		&configValue,
		audio.NewLibrary(),
		&audio.Player{},
		scrobble.New(),
		newTestMusicBrainzClient(configValue),
		vault.New(),
		newTestAppStateStore(t),
		func(tea.Msg) {},
	)
	require.NoError(t, err)
	model.setState(uiLibrary)

	// The whichkey card in a view state carries the library view actions.
	model.Update(tea.KeyPressMsg{Code: ' '})
	require.True(t, model.whichkeyModel.IsVisible(), "open actions press must show the card")

	// 'z' is not a whichkey binding, so it must neither change state nor dispatch.
	updatedModel, _ := model.Update(tea.KeyPressMsg{Code: 'z'})
	model = updatedModel.(*UIModel)
	assert.Equal(t, uiLibrary, model.state, "an unmapped whichkey key must not change state")
	assert.False(t, model.whichkeyModel.IsVisible(), "an unmapped whichkey key must close the card")
}
