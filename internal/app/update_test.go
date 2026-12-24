package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	keyring "github.com/zalando/go-keyring"

	"wired/internal/app/action"
	"wired/internal/app/components/dialog"
	"wired/internal/app/components/footer"
	"wired/internal/app/components/library"
	"wired/internal/app/components/playlist"
	"wired/internal/core/audio"
	"wired/internal/core/config"
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/scrobble"
	"wired/internal/core/terminal"
	"wired/internal/core/testutil"
	"wired/internal/core/theme"
	"wired/internal/core/vault"
)

func isTeaQuit(command tea.Cmd) bool {
	if command == nil {
		return false
	}

	_, ok := command().(tea.QuitMsg)

	return ok
}

// dialogKeyGraceTestMargin is the extra delay tests add past the dialog's key grace quiet period so keys are accepted.
const dialogKeyGraceTestMargin = 50 * time.Millisecond

// executeCmd runs a command with a short timeout and returns its message. It fails the test on timeout.
func executeCmd(t *testing.T, command tea.Cmd) tea.Msg {
	t.Helper()

	if command == nil {
		return nil
	}

	result := make(chan tea.Msg, 1)
	go func() { result <- command() }()

	select {
	case message := <-result:
		return message
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for command to produce a message")
		return nil
	}
}

// requireAppStateLoadCommand runs the given command, asserting it loads the persisted application state, and returns
// the resulting message.
func requireAppStateLoadCommand(t *testing.T, command tea.Cmd) appStateLoadResultMessage {
	t.Helper()

	require.NotNil(t, command, "returned cmd = nil, want an application state load command")

	message := executeCmd(t, command)
	loadResult, isLoadResult := message.(appStateLoadResultMessage)
	require.True(t, isLoadResult, "returned cmd produced %T, want appStateLoadResultMessage", message)

	return loadResult
}

func plantAudioFiles(t *testing.T, dir string, count int) {
	t.Helper()

	for index := range count {
		path := filepath.Join(dir, "track"+strconv.Itoa(index)+".mp3")
		require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))
	}
}

// initLogContains reports whether any logger's log contains substring.
func initLogContains(model *UIModel, substring string) bool {
	for _, entry := range model.logger.Logs() {
		if strings.Contains(entry.Message, substring) {
			return true
		}
	}

	return false
}

func initLastLog(model *UIModel) (string, logging.Level) {
	entries := model.logger.Logs()
	if len(entries) == 0 {
		return "", logging.LevelInfo
	}

	lastEntry := entries[len(entries)-1]

	return lastEntry.Message, lastEntry.Level
}

func assertCmdDoesNotChainLibraryCache(t *testing.T, command tea.Cmd) {
	t.Helper()

	if command == nil {
		return
	}

	result := make(chan tea.Msg, 1)
	go func() { result <- command() }()

	select {
	case message := <-result:
		_, isCacheLoad := message.(initializationLoadLibraryCacheResultMessage)
		assert.False(t, isCacheLoad, "user origin chained the init library cache load")
	case <-time.After(100 * time.Millisecond):
		// Blocked on the expire tick: the expected behavior.
	}
}

// seedMetatagsSelection seeds one track and leaves it under the library's album card cursor.
func seedMetatagsSelection(t *testing.T, model *UIModel) string {
	t.Helper()

	trackPath := "/music/album/01.flac"
	seedLibraryTrack(model, trackPath)
	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))
	model.setState(uiLibrary)

	model.Update(tea.KeyPressMsg{Code: 'l', Text: "l"})
	model.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})

	selectedPath, hasTrack := model.selectedTrackPath()
	require.True(t, hasTrack, "the seeded track must be selected")
	require.Equal(t, trackPath, selectedPath)

	return trackPath
}

// openMetatagsCard opens the metatags card for a track without running the load command.
func openMetatagsCard(model *UIModel, trackPath string, metatags audio.Metatags) {
	model.metatagsModel.Open(trackPath, metatags)
	model.setOpenOverlay(overlayMetatags)
}

// musicBrainzTestMetatags returns the base tags used by the MusicBrainz handler tests.
func musicBrainzTestMetatags() audio.Metatags {
	return audio.Metatags{
		"TITLE":  {"Old Title"},
		"ALBUM":  {"Old Album"},
		"ARTIST": {"Aphex Twin"},
	}
}

// musicBrainzTestMetadata returns MusicBrainz metadata that changes the test base tags.
func musicBrainzTestMetadata() musicbrainzapi.TrackMetadata {
	return musicbrainzapi.TrackMetadata{
		Title:       "Xtal",
		Album:       "Selected Ambient Works 85-92",
		Artist:      "Aphex Twin",
		AlbumArtist: "Aphex Twin",
		Artists:     []string{"Aphex Twin"},
		TrackNumber: "1",
		TrackTotal:  "13",
		Date:        "1992",
		Label:       "Apollo",
		Genres:      []string{"ambient"},
	}
}

// openMusicBrainzLoadingOverlay opens the MusicBrainz component in loading mode with a tracked cancel func.
func openMusicBrainzLoadingOverlay(model *UIModel, trackPath string, metatags audio.Metatags) *int {
	cancelCalls := new(int)
	model.metatagsModel.Open(trackPath, metatags)
	model.setOpenOverlay(overlayMetatags)
	model.musicBrainzMetatagsGeneration = 1
	model.musicBrainzMetatagsCancel = func() { *cancelCalls++ }
	model.musicBrainzModel.Open(trackPath, metatags, musicbrainzapi.NewLookupProgress(3))
	model.setOpenOverlay(overlayMusicBrainz)

	return cancelCalls
}

// openMusicBrainzReviewOverlay opens the MusicBrainz component directly in review mode.
func openMusicBrainzReviewOverlay(
	t *testing.T,
	model *UIModel,
	trackPath string,
	metatags audio.Metatags,
	metadata musicbrainzapi.TrackMetadata,
) {
	t.Helper()

	model.metatagsModel.Open(trackPath, metatags)
	model.setOpenOverlay(overlayMetatags)
	model.musicBrainzModel.Open(trackPath, metatags, musicbrainzapi.NewLookupProgress(3))
	require.Positive(t, model.musicBrainzModel.OpenReview(metadata), "the test metadata must produce a diff")
	model.setOpenOverlay(overlayMusicBrainz)
}

// copyAudioTestTrack copies a core audio testdata track into a temporary directory so write tests never mutate the fixture.
func copyAudioTestTrack(t *testing.T, trackName string) string {
	t.Helper()

	trackData, err := os.ReadFile(filepath.Join("..", "core", "audio", "testdata", trackName))
	require.NoError(t, err)

	trackPath := filepath.Join(t.TempDir(), trackName)
	require.NoError(t, os.WriteFile(trackPath, trackData, 0o644))

	return trackPath
}

// isolateConfigHome points the config and cache files at a temporary directory and creates the wire_d directory.
func isolateConfigHome(t *testing.T) {
	t.Helper()

	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	require.NoError(t, os.MkdirAll(filepath.Join(configHome, "wire_d"), 0o755))
}

func TestConfigLoadedInitOriginError(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	loadError := errors.New("[config:Load] parse config file: boom")
	_, command := model.Update(configLoadedMessage{
		config:           &config.Config{},
		isConfigDefaults: false,
		origin:           configLoadOriginInit,
		err:              loadError,
	})

	assert.Nil(t, command, "returned cmd should be nil on error")
	assert.True(t, initLogContains(model, loadError.Error()), "log missing error %q", loadError.Error())

	text, logType := initLastLog(model)
	assert.Equal(t, logging.LevelWarning, logType, "last log type = %v, want LevelWarning (text: %q)", logType, text)
}

func TestConfigDirectoryOpenResultMessageError(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiInitializing)

	openError := errors.New("[ui:openWithSystemHandler] open config directory: boom")
	model.Update(configDirectoryOpenResultMessage{err: openError})

	assert.True(t, initLogContains(model, openError.Error()), "log missing error %q", openError.Error())

	text, logType := initLastLog(model)
	assert.Equal(t, logging.LevelWarning, logType, "last log type = %v, want LevelWarning (text: %q)", logType, text)
}

func TestConfigDirectoryOpenResultMessageSuccessStaysSilent(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiInitializing)

	logCountBefore := len(model.logger.Logs())
	model.Update(configDirectoryOpenResultMessage{})

	assert.Equal(
		t,
		logCountBefore,
		len(model.logger.Logs()),
		"successful open should append no log line",
	)
}

func TestConfigLoadedInitOriginDefaults(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	defaultsConfig := config.Defaults()
	defaultsConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:           &defaultsConfig,
		isConfigDefaults: true,
		origin:           configLoadOriginInit,
		err:              nil,
	})

	assert.True(t, initLogContains(model, "no config file found, loading one using defaults"))

	for _, entry := range model.logger.Logs() {
		if strings.Contains(entry.Message, "[keymap:New]") || strings.Contains(entry.Message, "falling back") {
			t.Errorf("unexpected keymap error log on defaults: %q", entry.Message)
		}
	}

	assert.NotNil(t, command, "returned cmd = nil, want non-nil (libraries present)")
}

func TestConfigLoadedInitOriginInvalidLibraryPaths(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	customConfig := config.Defaults()
	customConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:              &customConfig,
		isConfigDefaults:    false,
		invalidLibraryPaths: []string{"/this/path/does/not/exist"},
		err:                 nil,
	})

	assert.True(t, initLogContains(model, "invalid path found (╥﹏╥): /this/path/does/not/exist"))

	assert.NotNil(t, command, "returned cmd = nil, want non-nil (libraries present)")
}

func TestConfigLoadedInitOriginHappyPath(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	initialKeyMap := model.keyMap

	customConfig := config.Defaults()
	customConfig.Theme.Surface = "#ff0000"
	customConfig.Keybinds.MoveLeft = []string{"j"}
	customConfig.Keybinds.MoveRight = []string{"k"}
	customConfig.Keybinds.Select = []string{"enter"}
	customConfig.Keybinds.Quit = []string{"q"}
	customConfig.Keybinds.MoveUp = []string{"ctrl+k"}
	customConfig.Keybinds.MoveDown = []string{"ctrl+j"}
	customConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:           &customConfig,
		isConfigDefaults: false,
		origin:           configLoadOriginInit,
		err:              nil,
	})

	assert.Equal(t, customConfig, *model.config)

	wantTheme := theme.New(customConfig.Theme)
	assert.Equal(t, wantTheme, model.theme)

	wantKeyMap, err := keymap.New(customConfig.Keybinds)
	require.NoError(t, err)

	assert.Equal(t, wantKeyMap, model.keyMap)
	assert.NotEqual(t, initialKeyMap, model.keyMap, "model.keyMap unchanged after loading custom keybinds")

	assert.True(t, initLogContains(model, "config loaded successfully"))
	assert.True(t, initLogContains(model, "theme loaded successfully"))
	assert.True(t, initLogContains(model, "keybindings loaded successfully"))
	assert.False(t, initLogContains(model, "no config file found"))

	assert.NotNil(t, command, "returned cmd = nil, want non-nil (libraries present)")
}

func TestConfigLoadedInitOriginKeymapParseFailure(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	initialKeyMap := model.keyMap

	badConfig := config.Defaults()
	badConfig.Keybinds.Select = []string{}
	badConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:           &badConfig,
		isConfigDefaults: false,
		origin:           configLoadOriginInit,
		err:              nil,
	})

	assert.True(t, initLogContains(model, "[keymap:New]"))
	assert.True(t, initLogContains(model, "keybindings failed to load, fallbacking to previous bindings"))

	assert.Equal(t, initialKeyMap, model.keyMap, "model.keyMap changed on parse failure")
	assert.True(t, model.initializationModel.IsConfigError(), "expected modeConfigError on keymap parse failure")
	assert.Nil(t, command, "returned cmd = nil, want nil on keymap parse failure")
}

func TestConfigLoadedInitOriginNoLibrariesErrorsOut(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	emptyConfig := config.Defaults()
	emptyConfig.LibrariesPaths = []string{}

	_, command := model.Update(configLoadedMessage{
		config:           &emptyConfig,
		isConfigDefaults: false,
		origin:           configLoadOriginInit,
		err:              nil,
	})

	require.NotNil(t, command, "returned cmd = nil, want a cache load command after config")

	_, command = model.Update(initializationLoadLibraryCacheResultMessage{
		library: audio.NewLibrary(),
		err:     nil,
	})

	appStateLoad := requireAppStateLoadCommand(t, command)
	assert.Nil(t, appStateLoad.err)
	assert.False(
		t,
		appStateLoad.restoreQueue,
		"no library paths means there is no library to resolve the queue against",
	)
	assert.True(t, initLogContains(model, "no library paths found"))
	assert.True(t, model.initializationModel.IsConfigError(), "expected modeConfigError when no library paths")

	text, logType := initLastLog(model)
	assert.Equal(t, logging.LevelWarning, logType, "last log type = %v, want LevelWarning (text: %q)", logType, text)
}

func TestConfigLoadedInitOriginLibrariesEmitsCacheLoad(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	loadedConfig := config.Defaults()
	loadedConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:           &loadedConfig,
		isConfigDefaults: false,
		origin:           configLoadOriginInit,
		err:              nil,
	})

	require.NotNil(t, command, "returned cmd = nil, want a cache load command")

	message := unwrapBatchMsg(executeCmd(t, command))
	_, ok := message.(initializationLoadLibraryCacheResultMessage)
	require.True(t, ok, "cmd produced %T, want initializationLoadLibraryCacheResultMessage", message)
}

func TestConfigLoadedInitOriginEmptyLibraryCacheWarnsUser(t *testing.T) {
	// The cache load command reads the real user config dir, so set it like this.
	isolateConfigHome(t)

	model := newTestUI(t)

	loadedConfig := config.Defaults()
	loadedConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:           &loadedConfig,
		isConfigDefaults: false,
		origin:           configLoadOriginInit,
		err:              nil,
	})
	require.NotNil(t, command)

	message := unwrapBatchMsg(executeCmd(t, command))
	_, command = model.Update(message)

	appStateLoad := requireAppStateLoadCommand(t, command)
	assert.Nil(t, appStateLoad.err)
	assert.False(t, appStateLoad.restoreQueue, "an empty cache has no library to resolve the queue against")
	assert.True(t, initLogContains(model, "no songs found, you might want to discover them later~"))
	assert.False(
		t,
		model.initializationModel.IsConfigError(),
		"empty cache with library paths is not a config error",
	)
	assert.Equal(t, uiInitializing, model.state, "empty cache with library paths should land on initialization")
}

func TestVaultProbeFallsBackWhenConfigEnablesIt(t *testing.T) {
	// The keyring mock is process global, so this test does not run in parallel.
	isolateConfigHome(t)
	keyring.MockInitWithError(errors.New("keyring down"))

	model := newTestUI(t)

	loadedConfig := config.Defaults()
	loadedConfig.LibrariesPaths = []string{t.TempDir()}
	loadedConfig.UnsafeSecretVaultFallback = true

	_, command := model.Update(configLoadedMessage{
		config: &loadedConfig,
		origin: configLoadOriginInit,
	})
	require.NotNil(t, command)

	// The init config load batches the cache load with the secret store probe.
	for _, batchCommand := range command().(tea.BatchMsg) {
		message := executeCmd(t, batchCommand)
		if probe, ok := message.(vaultProbeResultMessage); ok {
			_, _ = model.Update(probe)
		}
	}

	assert.Equal(t, vault.StateFallback, model.vaultStore.State())
}

func TestVaultProbeStaysUnavailableWhenFallbackDisabled(t *testing.T) {
	isolateConfigHome(t)
	keyring.MockInitWithError(errors.New("keyring down"))

	model := newTestUI(t)

	loadedConfig := config.Defaults()
	loadedConfig.LibrariesPaths = []string{t.TempDir()}
	loadedConfig.UnsafeSecretVaultFallback = false

	_, command := model.Update(configLoadedMessage{
		config: &loadedConfig,
		origin: configLoadOriginInit,
	})
	require.NotNil(t, command)

	for _, batchCommand := range command().(tea.BatchMsg) {
		message := executeCmd(t, batchCommand)
		if probe, ok := message.(vaultProbeResultMessage); ok {
			_, _ = model.Update(probe)
		}
	}

	assert.Equal(t, vault.StateUnavailable, model.vaultStore.State())
}

func TestHandleUserConfigLoadedHappyPath(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	initialKeyMap := model.keyMap

	customConfig := config.Defaults()
	customConfig.Theme.Surface = "#ff0000"
	customConfig.Keybinds.MoveLeft = []string{"j"}
	customConfig.Keybinds.MoveRight = []string{"k"}
	customConfig.Keybinds.Select = []string{"enter"}
	customConfig.Keybinds.Quit = []string{"q"}
	customConfig.Keybinds.MoveUp = []string{"ctrl+k"}
	customConfig.Keybinds.MoveDown = []string{"ctrl+j"}
	customConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:           &customConfig,
		isConfigDefaults: false,
		err:              nil,
		origin:           configLoadOriginUser,
	})

	// The only cmd Update may return here is the notification expiry tick, not the init cache-load chaining.
	assertCmdDoesNotChainLibraryCache(t, command)

	assert.Equal(t, customConfig, *model.config)

	wantTheme := theme.New(customConfig.Theme)
	assert.Equal(t, wantTheme, model.theme)

	wantKeyMap, err := keymap.New(customConfig.Keybinds)
	require.NoError(t, err)
	assert.Equal(t, wantKeyMap, model.keyMap)
	assert.NotEqual(t, initialKeyMap, model.keyMap, "model.keyMap unchanged after loading custom keybinds")

	assert.True(t, model.notificationModel.HasActiveNotifications(), "expected success notification for user reload")
	assert.True(t, initLogContains(model, "config loaded successfully"), "user reload must log config progress")
	assert.True(t, initLogContains(model, "theme loaded successfully"), "user reload must log theme progress")
	assert.True(t, initLogContains(model, "keybindings loaded successfully"), "user reload must log keymap progress")
	assert.False(t, model.initializationModel.IsConfigError(), "user reload must not set config error")
	assert.Equal(t, uiBootstrapping, model.state, "user reload must not change state")
}

func TestHandleUserConfigLoadedErrorKeepsPreviousState(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	initialKeyMap := model.keyMap
	previousConfig := *model.config

	loadError := errors.New("[config:Load] parse config file: boom")
	_, command := model.Update(configLoadedMessage{
		config:           &config.Config{},
		isConfigDefaults: false,
		err:              loadError,
		origin:           configLoadOriginUser,
	})

	// The error notification queues an expiry cmd, so assert it is not a cache load and check user-visible feedback.
	assertCmdDoesNotChainLibraryCache(t, command)

	assert.True(t, model.notificationModel.HasActiveNotifications(), "expected error notification for user reload")
	assert.True(t, initLogContains(model, loadError.Error()), "user reload must log the load error")
	text, logLevel := initLastLog(model)
	assert.Equal(t, logging.LevelWarning, logLevel, "last log level = %v, want LevelWarning (text: %q)", logLevel, text)
	assert.False(t, model.initializationModel.IsConfigError(), "user reload error must not set config error")
	assert.Equal(t, previousConfig, *model.config, "config must stay unchanged on load error")
	assert.Equal(t, initialKeyMap, model.keyMap, "keymap must stay unchanged on load error")
}

func TestHandleUserConfigLoadedKeymapFailureKeepsPreviousKeymap(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	initialKeyMap := model.keyMap

	badConfig := config.Defaults()
	badConfig.Keybinds.Select = []string{}
	badConfig.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(configLoadedMessage{
		config:           &badConfig,
		isConfigDefaults: false,
		err:              nil,
		origin:           configLoadOriginUser,
	})

	// The failure notification queues an expiry cmd, so assert it is not a cache load and check the kept keymap.
	assertCmdDoesNotChainLibraryCache(t, command)

	// Previous keymap is kept so the session stays usable, error is logged and reported via notifications.
	assert.Equal(t, initialKeyMap, model.keyMap, "keymap must stay unchanged on keymap failure")
	assert.True(t, model.notificationModel.HasActiveNotifications(), "expected keymap failure notification")
	assert.True(t, initLogContains(model, "[keymap:New]"), "user reload keymap failure must log the parse error")
	assert.True(
		t,
		initLogContains(model, "keeping previous keybindings"),
		"user reload keymap failure must log fallback",
	)
	assert.False(t, model.initializationModel.IsConfigError(), "user reload keymap failure must not set config error")

	// The theme from the new config was already applied before the keymap failure.
	wantTheme := theme.New(badConfig.Theme)
	assert.Equal(t, wantTheme, model.theme)
}

func TestHandleUserConfigLoadedKeymapFailureInvalidatesProposalWhenAutoLookupDisabled(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	cancelCalls := 0
	model.musicBrainzProposalCancel = func() { cancelCalls++ }
	model.pendingMusicBrainzProposal = &musicbrainzapi.Proposal{TrackPath: "/music/song.flac"}
	initialGeneration := model.musicBrainzProposalGeneration

	badConfig := config.Defaults()
	badConfig.Keybinds.Select = []string{}
	badConfig.Metatag.MusicBrainzAutoLookup = false

	_, _ = model.Update(configLoadedMessage{
		config:           &badConfig,
		isConfigDefaults: false,
		err:              nil,
		origin:           configLoadOriginUser,
	})

	assert.Nil(t, model.pendingMusicBrainzProposal)
	assert.Equal(t, 1, cancelCalls)
	assert.Nil(t, model.musicBrainzProposalCancel)
	assert.Equal(t, initialGeneration+1, model.musicBrainzProposalGeneration)
}

func TestHandleUserConfigLoadedInvalidPathsNotifies(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)

	customConfig := config.Defaults()
	customConfig.LibrariesPaths = []string{t.TempDir()}

	model.Update(configLoadedMessage{
		config:              &customConfig,
		isConfigDefaults:    false,
		invalidLibraryPaths: []string{"/this/path/does/not/exist"},
		err:                 nil,
		origin:              configLoadOriginUser,
	})

	// The warning notification queues an expiry cmd, so assert both the log and the user-visible feedback.
	assert.True(t, initLogContains(model, "invalid path found"), "invalid paths must be logged")
	assert.True(
		t,
		model.notificationModel.HasActiveNotifications(),
		"invalid paths must notify the user (config.Load prunes them silently)",
	)
}

func TestConfigLoadDoubleTriggerGuard(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	model.state = uiPlaylist

	// The first reload starts a load and arms the guard, while the second must be rejected without touching anything.
	firstCommand := model.handleComponentAction(action.ReloadConfigAction{})
	assert.NotNil(t, firstCommand, "first reload should return a load cmd")
	assert.True(t, model.isConfigLoading, "first reload must arm the in-flight guard")

	command := model.handleComponentAction(action.ReloadConfigAction{})

	assert.Nil(t, command, "reload while a config load is in flight must be ignored")
	assert.True(t, model.isConfigLoading, "in-flight flag must stay set")
}

func TestConfigLoadGuardLifecycle(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	model.state = uiPlaylist

	// A successful user reload arms the flag.
	reloadCommand := model.handleComponentAction(action.ReloadConfigAction{})
	assert.NotNil(t, reloadCommand, "first reload should return a load cmd")
	assert.True(t, model.isConfigLoading, "reload must arm the in-flight guard")

	// The load cmd itself is not executed (it touches the real config dir).
	loadedConfig := config.Defaults()
	loadedConfig.LibrariesPaths = []string{t.TempDir()}

	_, _ = model.Update(configLoadedMessage{
		config:           &loadedConfig,
		isConfigDefaults: false,
		err:              nil,
		origin:           configLoadOriginUser,
	})
	assert.False(t, model.isConfigLoading, "arriving configLoadedMessage must reset the guard")
}

func TestHandleLoadedLibraryCachePopulatesLibrary(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	cache := map[string]*audio.AudioFile{
		"/music/boa/fool.flac": {Path: "/music/boa/fool.flac", Title: "Fool", Artist: "bôa", Album: "Twilight"},
		"/music/other.mp3":     {Path: "/music/other.mp3", Title: "Other"},
	}
	library := audio.NewLibrary()
	library.File = cache

	_, command := model.Update(initializationLoadLibraryCacheResultMessage{
		library: library,
		err:     nil,
	})

	assert.NotNil(t, command, "a cache hit must chain the application state load")
	assert.Equal(t, uiLibrary, model.state, "a non-empty cache should skip discovery and land on the library")
	assert.False(
		t,
		model.notificationModel.HasActiveNotifications(),
		"a successful cache load should not notify the user",
	)
	assert.Equal(t, cache, model.library.File, "library files should come straight from the cache")
	assert.NotEmpty(t, model.libraryModel.Catalog().Artists, "catalog should be built after a cache load")
	assert.NotEmpty(t, model.libraryModel.Catalog().Albums, "catalog should be built after a cache load")
}

func TestHandleErroredLibraryCacheWarnsUserAndFallsThrough(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.config.LibrariesPaths = []string{t.TempDir()}

	_, command := model.Update(initializationLoadLibraryCacheResultMessage{
		library: audio.NewLibrary(),
		err:     fmt.Errorf("[audio:LoadCache] read cache file: boom"),
	})

	// PushNotification queues a notification expiry cmd, which is batched into the returned command.
	assert.NotNil(t, command)
	assert.True(t, model.notificationModel.HasActiveNotifications(), "a failed cache read should notify the user")
	assert.Equal(
		t,
		uiInitializing,
		model.state,
		"a failed cache read should land on the initialization screen",
	)
	assert.False(
		t,
		model.initializationModel.IsConfigError(),
		"a failed cache read with library paths is not a config error",
	)
}

func TestHandleDiscoverFilesStartMessage(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 5

	_, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	message := discoverFilesStartMessage{
		progress:        audio.NewDiscoveryProgress(),
		discoveryCancel: cancel,
		generation:      7,
	}

	modelWithPaths := *model
	modelWithPaths.config.LibrariesPaths = []string{t.TempDir()}
	_, command := modelWithPaths.Update(message)

	require.NotNil(t, modelWithPaths.libraryDiscoveryCancel, "discoveryCancel = nil, want the cancel func")
	assert.Equal(t, uint64(7), modelWithPaths.libraryDiscoveryGeneration)
	require.NotNil(t, command, "returned cmd = nil, want the progress tick cmd")
}

func TestHandleDiscoverFilesStartMessageWithoutLibraryPaths(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	assert.Empty(t, model.config.LibrariesPaths)

	_, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	message := discoverFilesStartMessage{
		progress:        audio.NewDiscoveryProgress(),
		discoveryCancel: cancel,
		generation:      7,
	}

	_, _ = model.Update(message)

	require.Nil(t, model.libraryDiscoveryCancel, "discoveryCancel set despite no library paths")
	assert.True(t, model.notificationModel.HasActiveNotifications(), "want the no-paths notification")
}

func TestHandleDiscoveryProgressTickMessage(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 3
	model.libraryStatsModel.StartDiscovery()
	model.libraryDiscoveryCancel = func() {}

	progress := audio.NewDiscoveryProgress()
	progress.AddDiscovered(42)

	_, command := model.Update(discoveryProgressTickMessage{
		progress:   progress,
		generation: 3,
	})

	assert.NotNil(t, command, "returned cmd = nil, want the next tick cmd")
	assert.Equal(
		t,
		42,
		model.libraryStatsModel.DiscoveredFilesCount(),
		"ticked discovered count should reach the component",
	)

	// A stale generation must not update the display nor re-arm the tick chain.
	progressStale := audio.NewDiscoveryProgress()
	progressStale.AddDiscovered(99)
	_, command = model.Update(discoveryProgressTickMessage{
		progress:   progressStale,
		generation: 2,
	})
	assert.Nil(t, command, "stale tick should not re-arm the tick chain")
}

func TestHandleDiscoverFilesResultMessageStaleGeneration(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10

	sentinelCanceled := false
	model.libraryDiscoveryCancel = func() { sentinelCanceled = true }

	initialLogCount := len(model.logger.Logs())

	_, command := model.Update(discoverFilesResultMessage{
		library:    nil,
		err:        nil,
		generation: 5,
	})

	assert.Nil(t, command, "returned cmd should be nil on stale generation")
	assert.False(t, sentinelCanceled, "stale result cleared discoveryCancel")

	assert.NotNil(
		t,
		model.libraryDiscoveryCancel,
		"discoveryCancel = nil, want unchanged sentinel on stale generation",
	)

	assert.Len(t, model.logger.Logs(), initialLogCount, "logCount changed on stale")
}

func TestHandleDiscoverFilesResultMessageCurrentGeneration(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10

	sentinelCanceled := false
	model.libraryDiscoveryCancel = func() { sentinelCanceled = true }

	discoveredProgress := audio.NewDiscoveryProgress()
	discoveredProgress.AddDiscovered(1)

	_, command := model.Update(discoverFilesResultMessage{
		library:    audio.NewLibrary(),
		progress:   discoveredProgress,
		err:        nil,
		generation: 10,
	})

	assert.NotNil(t, command, "returned cmd should be the next-step parse cmd on current generation result")
	assert.False(t, sentinelCanceled, "current result should replace discoveryCancel, not call it")
	require.NotNil(
		t,
		model.libraryDiscoveryCancel,
		"discoveryCancel = nil, want the parse cancel func registered before dispatch",
	)

	// The parse phase continues under the pipeline's generation.
	assert.Equal(t, uint64(10), model.libraryDiscoveryGeneration)
}

func TestHandleDiscoverFilesResultMessageError(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10

	discoveryError := errors.New("[audio:DiscoverFiles] walk failed")
	_, command := model.Update(discoverFilesResultMessage{
		library:    nil,
		err:        discoveryError,
		generation: 10,
	})

	assert.Nil(t, command, "returned cmd should be nil on error result")
	assert.Empty(t, model.logger.Logs(), "discovery errors should not log")
}

func TestHandleWindowResize(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	_, command := model.Update(tea.WindowSizeMsg{Width: 100, Height: 40})

	assert.Equal(t, 100, model.windowWidth)
	assert.Equal(t, 40, model.windowHeight)
	raw, isRaw := findMessage[tea.RawMsg](executeBatchTree(t, command))
	require.True(t, isRaw, "a window resize must ask the terminal for fresh dimensions")
	assert.Equal(t, terminal.SizeQuerySequence(), raw.Msg)
}

func TestHandleKeyPressMsgQuit(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	sentinelCanceled := false
	model.libraryDiscoveryCancel = func() { sentinelCanceled = true }

	_, command := model.Update(tea.KeyPressMsg{Mod: tea.ModCtrl, Code: 'd'})

	require.True(t, isTeaQuit(command), "returned cmd is not tea.Quit")
	assert.True(t, sentinelCanceled, "cancelCurrentLibraryDiscovery was not called on quit")
	assert.Nil(t, model.libraryDiscoveryCancel, "discoveryCancel = non-nil, want nil after quit")
}

func TestHandleKeyPressMsgQuitDoesNotMatchNonQuitKey(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	_, command := model.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})

	assert.Nil(t, command, "returned cmd should be nil for unmatched key")
}

func TestHandleKeyPressMsgForwardsToComponentReload(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.initializationModel.SetConfigError()
	model.setState(uiInitializing)

	sentinelCanceled := false
	model.libraryDiscoveryCancel = func() { sentinelCanceled = true }

	_, command := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	require.NotNil(t, command, "returned cmd = nil, want non-nil for reload action")

	assert.True(t, sentinelCanceled, "cancelCurrentLibraryDiscovery was not called on reload")
	assert.Equal(t, uiInitializing, model.state, "reload should stay on the initialization screen")
	assert.True(t, initLogContains(model, "reloading config..."))
}

func TestHandleKeyPressMsgForwardsToComponentProceed(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiInitializing)

	model.Update(tea.KeyPressMsg{Code: 'l', Text: "l"})
	model.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})

	sentinelCanceled := false
	model.libraryDiscoveryCancel = func() { sentinelCanceled = true }

	_, command := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Nil(t, command, "returned cmd should be nil for proceed action")

	assert.True(t, sentinelCanceled, "cancelCurrentLibraryDiscovery was not called on proceed")
	assert.Equal(t, uiPlaylist, model.state)
	assert.True(t, initLogContains(model, "proceeding without libraries"))
}

func TestHandleKeyPressMsgViewLogsQuickJump(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.logger.Append(logging.LevelInfo, "hello log")

	_, command := model.Update(tea.KeyPressMsg{Code: '0', Text: "0"})

	assert.Nil(t, command, "returned cmd = non-nil, want nil for the logs quick jump")
	assert.Equal(t, uiLogs, model.state)
	assert.Contains(t, testutil.StripANSI(model.logsModel.Render(80, 24)), "hello log")
}

func TestHandleKeyPressMsgLogsNavigation(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLogs)
	model.logger.Append(logging.LevelInfo, "first")
	model.logger.Append(logging.LevelInfo, "second")
	model.logsModel.Open()

	tailFocusedRender := model.logsModel.Render(80, 24)

	model.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	previousFocusedRender := model.logsModel.Render(80, 24)

	assert.NotEqual(
		t,
		tailFocusedRender,
		previousFocusedRender,
		"k must move the focused highlight to the previous log",
	)
	rendered := testutil.StripANSI(previousFocusedRender)
	assert.Contains(t, rendered, "first")
	assert.Contains(t, rendered, "second")

	model.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	assert.Equal(
		t,
		tailFocusedRender,
		model.logsModel.Render(80, 24),
		"moving back to the newest log must render the same tail-focused state",
	)
}

func TestHandleKeyPressMsgMoveLeftIsNoOp(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	_, command := model.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})

	assert.Nil(t, command, "returned cmd should be nil for move left (NoAction)")
}

func TestHandleKeyPressMsgPlayPauseIsPlaylistScoped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		state      uiState
		keyPress   tea.KeyPressMsg
		wantRouted bool
	}{
		{
			name:       "playlist play or pause",
			state:      uiPlaylist,
			keyPress:   tea.KeyPressMsg{Code: 'p', Text: "p"},
			wantRouted: true,
		},
		{
			name:       "library play or pause",
			state:      uiLibrary,
			keyPress:   tea.KeyPressMsg{Code: 'p', Text: "p"},
			wantRouted: false,
		},
		{
			name:       "playlist play or pause loaded",
			state:      uiPlaylist,
			keyPress:   tea.KeyPressMsg{Code: 'P', Text: "P"},
			wantRouted: true,
		},
		{
			name:       "library play or pause loaded",
			state:      uiLibrary,
			keyPress:   tea.KeyPressMsg{Code: 'P', Text: "P"},
			wantRouted: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.setState(test.state)

			model.Update(test.keyPress)

			renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
			if test.wantRouted {
				assert.Contains(
					t,
					renderedNotifications,
					"the queue is empty, nothing to play w_w",
					"the play/pause key must reach the playback handler where it is bound",
				)
			} else {
				assert.NotContains(
					t,
					renderedNotifications,
					"the queue is empty, nothing to play w_w",
					"the play/pause key must not route outside the playlist screen",
				)
			}
		})
	}
}

func TestHandleKeyPressMsgPlayPauseIgnoredWithoutFooter(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiInitializing)

	model.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})

	renderedNotifications := model.notificationModel.Render(80, 24)
	assert.NotContains(
		t,
		flattenRender(testutil.StripANSI(renderedNotifications)),
		"the queue is empty, nothing to play w_w",
		"play/pause must not route while the footer is not rendered",
	)
}

func TestHandleKeyPressMsgWhichKeyRouting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		sequence     []tea.KeyPressMsg
		wantHidden   bool
		wantState    uiState
		wantStateSet bool
	}{
		{
			name:       "open actions opens the card and go back closes it keeping the state",
			sequence:   []tea.KeyPressMsg{{Code: ' '}, {Code: tea.KeyEscape}},
			wantHidden: true,
			wantState:  uiPlaylist,
		},
		{
			name:       "unmapped key while card is open closes it and does nothing",
			sequence:   []tea.KeyPressMsg{{Code: ' '}, {Code: 'x', Text: "x"}},
			wantHidden: true,
			wantState:  uiPlaylist,
		},
		{
			name:       "open actions while card is open closes it keeping the state",
			sequence:   []tea.KeyPressMsg{{Code: ' '}, {Code: ' '}},
			wantHidden: true,
			wantState:  uiPlaylist,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.setState(uiPlaylist)

			for _, keyPress := range test.sequence {
				model.Update(keyPress)
			}

			assert.Equal(t, test.wantHidden, !model.whichkeyModel.IsVisible(), "whichkey card visibility mismatch")

			if test.wantStateSet {
				assert.Equal(t, test.wantState, model.state)
			}
		})
	}
}

func TestHandleKeyPressMsgIgnoresModifierOnlyKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		keyPress tea.KeyPressMsg
	}{
		{name: "left shift", keyPress: tea.KeyPressMsg{Code: tea.KeyLeftShift, Mod: tea.ModShift}},
		{name: "right shift", keyPress: tea.KeyPressMsg{Code: tea.KeyRightShift, Mod: tea.ModShift}},
		{name: "left ctrl", keyPress: tea.KeyPressMsg{Code: tea.KeyLeftCtrl, Mod: tea.ModCtrl}},
		{name: "right ctrl", keyPress: tea.KeyPressMsg{Code: tea.KeyRightCtrl, Mod: tea.ModCtrl}},
		{name: "left alt", keyPress: tea.KeyPressMsg{Code: tea.KeyLeftAlt, Mod: tea.ModAlt}},
		{name: "right alt", keyPress: tea.KeyPressMsg{Code: tea.KeyRightAlt, Mod: tea.ModAlt}},
		{name: "left super", keyPress: tea.KeyPressMsg{Code: tea.KeyLeftSuper, Mod: tea.ModSuper}},
		{name: "right super", keyPress: tea.KeyPressMsg{Code: tea.KeyRightSuper, Mod: tea.ModSuper}},
		{name: "left hyper", keyPress: tea.KeyPressMsg{Code: tea.KeyLeftHyper, Mod: tea.ModHyper}},
		{name: "right hyper", keyPress: tea.KeyPressMsg{Code: tea.KeyRightHyper, Mod: tea.ModHyper}},
		{name: "left meta", keyPress: tea.KeyPressMsg{Code: tea.KeyLeftMeta, Mod: tea.ModMeta}},
		{name: "right meta", keyPress: tea.KeyPressMsg{Code: tea.KeyRightMeta, Mod: tea.ModMeta}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.setState(uiPlaylist)
			model.Update(tea.KeyPressMsg{Code: ' '})

			_, command := model.Update(test.keyPress)

			assert.Nil(t, command, "a bare modifier must not schedule work")
			assert.True(t, model.whichkeyModel.IsVisible(), "a bare modifier must not close the whichkey card")
			assert.False(t, model.notificationModel.HasActiveNotifications(), "a bare modifier must not notify")
		})
	}
}

func TestHandleKeyPressMsgShiftChordAfterModifierPress(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)

	model.Update(tea.KeyPressMsg{Code: ' '})
	model.Update(tea.KeyPressMsg{Code: tea.KeyLeftShift, Mod: tea.ModShift})
	assert.True(t, model.whichkeyModel.IsVisible(), "the shift press must leave the whichkey card open")

	model.Update(tea.KeyPressMsg{Code: 'P', Text: "P", BaseCode: 'p', Mod: tea.ModShift})
	assert.False(
		t,
		model.whichkeyModel.IsVisible(),
		"the shifted letter must close the whichkey card through its binding",
	)

	renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, renderedNotifications, "there is nothing under the cursor to enqueue")
}

func TestHandleKeyPressMsgWhichKeyDoesNotSinkIntoInitializing(t *testing.T) {
	t.Parallel()

	// During bootstrapping (pre-initialization) keys are swallowed entirely.
	model := newTestUI(t)
	require.Equal(t, uiBootstrapping, model.state)

	_, command := model.Update(tea.KeyPressMsg{Code: ' ', Text: " "})

	assert.Nil(t, command, "returned cmd should be nil while bootstrapping")
	assert.False(t, model.whichkeyModel.IsVisible(), "whichkey must not capture keys while bootstrapping")

	// Once the initialization screen is confirmed, whichkey stays out of it too.
	model.setState(uiInitializing)

	_, command = model.Update(tea.KeyPressMsg{Code: ' ', Text: " "})

	assert.Nil(t, command, "returned cmd should be nil while initializing")
	assert.False(t, model.whichkeyModel.IsVisible(), "whichkey must not capture keys during initialization")
}

func TestHandleKeyPressMsgDialogGate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		prepare        func(model *UIModel)
		keyPress       tea.KeyPressMsg
		wantDialogOpen bool
		wantDiscovery  bool
	}{
		{
			name: "key inside the grace quiet period is dropped",
			prepare: func(model *UIModel) {
				model.setState(uiLibrary)
				model.handleComponentAction(action.OpenConfirmDialogAction{
					Text:          "question?",
					ConfirmAction: action.DiscoverLibraryFullAction{},
				})
			},
			keyPress:       tea.KeyPressMsg{Code: 'h', Text: "h"},
			wantDialogOpen: true,
			wantDiscovery:  false,
		},
		{
			name: "key after the grace quiet period reaches the dialog",
			prepare: func(model *UIModel) {
				model.setState(uiLibrary)
				model.handleComponentAction(action.OpenConfirmDialogAction{
					Text:          "question?",
					ConfirmAction: action.DiscoverLibraryFullAction{},
				})
				time.Sleep(dialog.KeyGraceQuietPeriod + dialogKeyGraceTestMargin)
			},
			keyPress:       tea.KeyPressMsg{Code: 'h', Text: "h"},
			wantDialogOpen: true,
			wantDiscovery:  false,
		},
		{
			name: "go back closes the dialog without dispatching",
			prepare: func(model *UIModel) {
				model.setState(uiLibrary)
				model.handleComponentAction(action.OpenConfirmDialogAction{
					Text:          "question?",
					ConfirmAction: action.DiscoverLibraryFullAction{},
				})
				time.Sleep(dialog.KeyGraceQuietPeriod + dialogKeyGraceTestMargin)
			},
			keyPress:       tea.KeyPressMsg{Code: tea.KeyEscape},
			wantDialogOpen: false,
			wantDiscovery:  false,
		},
		{
			name: "keys while the dialog is open do not reach the whichkey overlay",
			prepare: func(model *UIModel) {
				model.setState(uiLibrary)
				model.handleComponentAction(action.OpenConfirmDialogAction{
					Text:          "question?",
					ConfirmAction: action.DiscoverLibraryFullAction{},
				})
				time.Sleep(dialog.KeyGraceQuietPeriod + dialogKeyGraceTestMargin)
				model.whichkeyModel.SetBindings(model.commandBindingsFor(uiLibrary))
				model.whichkeyModel.HandleMessage(tea.KeyPressMsg{Code: ' '})
			},
			keyPress:       tea.KeyPressMsg{Code: 'x', Text: "x"},
			wantDialogOpen: true,
			wantDiscovery:  false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			test.prepare(model)
			whichKeyVisibleBefore := model.whichkeyModel.IsVisible()

			_, command := model.Update(test.keyPress)

			assert.Equal(t, test.wantDialogOpen, model.dialogModel.IsOpen(), "dialog visibility mismatch")
			assert.Equal(
				t,
				whichKeyVisibleBefore,
				model.whichkeyModel.IsVisible(),
				"whichkey visibility must not change while the dialog gate holds the key",
			)

			if test.wantDiscovery {
				require.NotNil(t, command, "confirm must return the discovery start cmd")

				startMessage := executeCmd(t, command)
				_, isDiscoveryStart := startMessage.(discoverFilesStartMessage)
				assert.True(t, isDiscoveryStart, "confirm must dispatch the discovery pipeline start")
			} else {
				assert.Nil(t, command, "returned cmd = non-nil, want nil")
			}
		})
	}
}

func TestHandleKeyPressMsgDialogConfirmDispatchesDiscovery(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.handleComponentAction(action.OpenConfirmDialogAction{
		Text:          "question?",
		ConfirmAction: action.DiscoverLibraryFullAction{},
	})

	// Cross the key grace quiet period (which absorbs the open keypress's auto-repeat tail), then move the cursor to
	// the confirm button before confirming.
	time.Sleep(dialog.KeyGraceQuietPeriod + dialogKeyGraceTestMargin)
	model.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})

	_, command := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	require.NotNil(t, command, "confirm must return the discovery start cmd")
	assert.False(t, model.dialogModel.IsOpen(), "confirm must close the dialog")

	startMessage := executeCmd(t, command)
	start, isDiscoveryStart := startMessage.(discoverFilesStartMessage)
	require.True(t, isDiscoveryStart, "confirm must dispatch the discovery pipeline start")

	// The dispatched action runs the same pipeline as a direct DiscoverLibraryFullAction: it starts from scratch under
	// the first generation, carrying the cancel func the root registers when the start message is handled.
	require.NotNil(t, start.discoveryCancel, "discovery start must carry the cancel func")
	assert.Equal(t, uint64(1), start.generation, "confirm must start the first discovery generation")
}

func TestHandleKeyPressMsgQuitWhileDialogOpen(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.handleComponentAction(action.OpenConfirmDialogAction{
		Text:          "question?",
		ConfirmAction: action.DiscoverLibraryFullAction{},
	})

	_, command := model.Update(tea.KeyPressMsg{Mod: tea.ModCtrl, Code: 'd'})

	require.True(t, isTeaQuit(command), "quit must stay reachable while the dialog is open")
}

func TestHandleComponentAction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		action        action.Action
		wantQuit      bool
		wantCmdNonNil bool
		wantState     uiState
		wantStateSet  bool
		wantOverlay   uiOverlay
		wantLogSubstr string
		wantCanceled  bool
		wantCleared   bool
		skipLogCheck  bool
	}{
		{
			name:         "nil action returns nil",
			action:       nil,
			skipLogCheck: true,
		},
		{
			name:         "NoAction returns nil",
			action:       action.NoAction{},
			skipLogCheck: true,
		},
		{
			name:         "QuitAction returns tea.Quit and clears cancel",
			action:       action.QuitAction{},
			wantQuit:     true,
			wantCanceled: true,
			wantCleared:  true,
			skipLogCheck: true,
		},
		{
			name:          "ReloadConfigAction returns load cmd and keeps the current state",
			action:        action.ReloadConfigAction{},
			wantCmdNonNil: true,
			wantCanceled:  true,
			wantCleared:   true,
			skipLogCheck:  true,
		},
		{
			name:          "OpenConfigDirectoryAction returns the directory open cmd",
			action:        action.OpenConfigDirectoryAction{},
			wantCmdNonNil: true,
			skipLogCheck:  true,
		},
		{
			name:          "DiscoverLibraryFullAction returns discovery start cmd",
			action:        action.DiscoverLibraryFullAction{},
			wantCmdNonNil: true,
			wantCanceled:  true,
			wantCleared:   true,
			skipLogCheck:  true,
		},
		{
			name:          "ProceedFromInitAction returns nil, goes to playlist, and offers the onboarding",
			action:        action.ProceedFromInitAction{},
			wantState:     uiPlaylist,
			wantStateSet:  true,
			wantOverlay:   overlayOnboarding,
			wantLogSubstr: "proceeding without libraries",
			wantCanceled:  true,
			wantCleared:   true,
		},
		{
			name:         "OpenPlaylistAction returns nil and goes to playlist",
			action:       action.OpenPlaylistAction{},
			wantState:    uiPlaylist,
			wantStateSet: true,
			skipLogCheck: true,
		},
		{
			name:         "OpenLogsAction returns nil and goes to logs",
			action:       action.OpenLogsAction{},
			wantState:    uiLogs,
			wantStateSet: true,
			skipLogCheck: true,
		},
		{
			name:         "OpenLibraryStatsAction returns nil and opens the stats overlay",
			action:       action.OpenLibraryStatsAction{},
			wantOverlay:  overlayLibraryStats,
			skipLogCheck: true,
		},
		{
			name:         "OpenLastfmAction returns nil and opens the last.fm overlay",
			action:       action.OpenLastfmAction{},
			wantOverlay:  overlayLastfm,
			skipLogCheck: true,
		},
		{
			name:         "ToggleOnboardingAction returns nil and opens the onboarding overlay",
			action:       action.ToggleOnboardingAction{},
			wantOverlay:  overlayOnboarding,
			skipLogCheck: true,
		},
		{
			name:         "ActionCommand returns the carried cmd",
			action:       action.ActionCommand{Command: tea.Quit},
			wantQuit:     true,
			skipLogCheck: true,
		},
		{
			name: "OpenConfirmDialogAction opens the dialog and returns nil",
			action: action.OpenConfirmDialogAction{
				Text:          "question?",
				ConfirmAction: action.DiscoverLibraryFullAction{},
			},
			skipLogCheck: true,
		},
		{
			name:         "unknown action returns nil",
			action:       struct{}{},
			skipLogCheck: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)

			sentinelCanceled := false
			model.libraryDiscoveryCancel = func() { sentinelCanceled = true }

			command := model.handleComponentAction(test.action)

			if test.wantQuit {
				require.True(t, isTeaQuit(command), "returned cmd is not tea.Quit")
			} else if test.wantCmdNonNil {
				require.NotNil(t, command, "returned cmd = nil, want non-nil")
			} else {
				assert.Nil(t, command, "returned cmd = non-nil, want nil")
			}

			if _, isOpenDialog := test.action.(action.OpenConfirmDialogAction); isOpenDialog {
				assert.True(t, model.dialogModel.IsOpen(), "OpenConfirmDialogAction must open the dialog")
			}

			if test.wantCanceled {
				assert.True(t, sentinelCanceled, "cancelCurrentLibraryDiscovery was not called")
			}

			if test.wantCleared {
				assert.Nil(
					t,
					model.libraryDiscoveryCancel,
					"discoveryCancel = non-nil, want nil after action",
				)
			}

			if test.wantStateSet {
				assert.Equal(t, test.wantState, model.state)
			}

			if test.wantOverlay != overlayNone {
				assert.Equal(
					t,
					test.wantOverlay,
					model.openOverlay,
					"the expected overlay must be open after its action",
				)
			}

			if !test.skipLogCheck {
				assert.True(
					t,
					initLogContains(model, test.wantLogSubstr),
					"missing log line containing %q",
					test.wantLogSubstr,
				)
			}
		})
	}
}

func TestHandleKeyPressMsgLibraryStatsOverlayIsModal(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.openOverlay = overlayLibraryStats

	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.Equal(t, overlayNone, model.openOverlay, "escape must close the library stats overlay")

	model.openOverlay = overlayLibraryStats
	model.Update(tea.KeyPressMsg{Code: ' '})
	assert.False(t, model.whichkeyModel.IsVisible(), "whichkey must stay disabled while an overlay is open")

	model.Update(tea.KeyPressMsg{Code: '2'})
	assert.Equal(t, uiLibrary, model.state, "a quick-jump must not fire while an overlay is open")
}

func TestHandleKeyPressMsgLastfmOverlayIsModal(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiPlaylist)
	model.openOverlay = overlayLastfm

	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.Equal(t, overlayNone, model.openOverlay, "escape must close the last.fm overlay")

	model.openOverlay = overlayLastfm
	model.Update(tea.KeyPressMsg{Code: ' '})
	assert.False(t, model.whichkeyModel.IsVisible(), "whichkey must stay disabled while an overlay is open")
}

func TestHandleKeyPressMsgOnboardingOverlayIsModal(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.openOverlay = overlayOnboarding

	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.Equal(t, overlayNone, model.openOverlay, "escape must close the onboarding for the session")

	model.openOverlay = overlayOnboarding
	model.Update(tea.KeyPressMsg{Code: ' '})
	assert.False(t, model.whichkeyModel.IsVisible(), "whichkey must stay disabled while the onboarding is open")

	model.Update(tea.KeyPressMsg{Code: '2'})
	assert.Equal(t, uiLibrary, model.state, "a quick-jump must not fire while the onboarding is open")
}

func TestHandleKeyPressMsgOnboardingSelectOpensDisableDialog(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.openOverlay = overlayOnboarding

	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.True(t, model.dialogModel.IsOpen(), "select must open the disable confirmation")
	assert.Equal(t, overlayOnboarding, model.openOverlay, "the onboarding must stay behind the dialog")
}

func TestHandleInitializationLoadLibraryCacheResultOffersOnboarding(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	cacheLibrary := audio.NewLibrary()
	cacheLibrary.Add("/music/track.wav", 10)

	model.handleInitializationLoadLibraryCacheResult(
		initializationLoadLibraryCacheResultMessage{library: cacheLibrary},
	)

	assert.Equal(t, uiLibrary, model.state)
	assert.Equal(t, overlayOnboarding, model.openOverlay, "a cache-hit startup must offer the onboarding")
}

func TestHandleInitializationLoadLibraryCacheResultSkipsOnboardingWhenOptedOut(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.config.ShowOnboarding = false

	cacheLibrary := audio.NewLibrary()
	cacheLibrary.Add("/music/track.wav", 10)

	model.handleInitializationLoadLibraryCacheResult(
		initializationLoadLibraryCacheResultMessage{library: cacheLibrary},
	)

	assert.Equal(t, uiLibrary, model.state)
	assert.Equal(t, overlayNone, model.openOverlay, "an opted-out user must not see the onboarding")
}

func TestOpenOnboardingIfPendingShowsOncePerSession(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	model.openOnboardingIfPending()
	assert.Equal(t, overlayOnboarding, model.openOverlay, "the first call must offer the onboarding")

	model.setOpenOverlay(overlayNone)
	model.openOnboardingIfPending()
	assert.Equal(t, overlayNone, model.openOverlay, "closing the onboarding must not re-open it this session")
}

func TestDisableOnboardingActionPersistsOptOut(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)
	require.NoError(t, os.MkdirAll(filepath.Join(configRoot, "wire_d"), 0o755))

	model := newTestUI(t)
	model.config.ShowOnboarding = true
	model.configPersistable = true
	model.openOverlay = overlayOnboarding

	command := model.handleComponentAction(action.DisableOnboardingAction{})
	require.NotNil(t, command, "disabling the onboarding must persist the config")

	assert.False(t, model.config.ShowOnboarding, "the flag must be disabled in memory")
	assert.Equal(t, overlayNone, model.openOverlay, "the onboarding must close")
	assert.False(
		t,
		model.notificationModel.HasActiveNotifications(),
		"success must not be claimed before the save settles",
	)

	result, ok := executeCmd(t, command).(configSaveResultMessage)
	require.True(t, ok, "command did not produce a configSaveResultMessage")
	require.NoError(t, result.err)

	model.Update(result)
	assert.True(t, model.notificationModel.HasActiveNotifications(), "a settled save must claim success")

	loadedConfig, _, _, err := config.Load()
	require.NoError(t, err)
	assert.False(t, loadedConfig.ShowOnboarding, "the opt-out must survive a reload")
}

func TestDisableOnboardingActionRefusesAfterFailedConfigLoad(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.configPersistable = true
	model.config.ShowOnboarding = true
	model.openOverlay = overlayOnboarding

	model.handleConfigLoadedMessage(configLoadedMessage{
		err:    errors.New("invalid toml"),
		origin: configLoadOriginUser,
	})

	require.False(t, model.configPersistable, "a failed reload must revoke the persistence guard")

	command := model.handleComponentAction(action.DisableOnboardingAction{})
	assert.Nil(t, command, "a failed load must not trigger a config save")
	assert.True(t, model.config.ShowOnboarding, "the opt-out must not be flipped in memory")

	renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, renderedNotifications, "the config did not load, so the onboarding cannot be disabled")
}

func TestHandleConfigSaveResultMessageReportsFailure(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	model.handleConfigSaveResultMessage(configSaveResultMessage{
		err: errors.New("disk is full"),
	})

	renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, renderedNotifications, "could not save the config: disk is full")
	assert.NotContains(t, renderedNotifications, "the onboarding will not show on startup again~")
}

func TestHandleKeyPressMsgWhichKeyOpensOverlays(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		openKey     rune
		wantOverlay uiOverlay
	}{
		{name: "library_stats action opens the stats overlay", openKey: 's', wantOverlay: overlayLibraryStats},
		{name: "lastfm action opens the last.fm overlay", openKey: 'l', wantOverlay: overlayLastfm},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.setState(uiLibrary)

			model.Update(tea.KeyPressMsg{Code: ' '})
			require.True(t, model.whichkeyModel.IsVisible(), "open actions must show the card")

			model.Update(tea.KeyPressMsg{Code: test.openKey, Text: string(test.openKey)})

			assert.Equal(t, test.wantOverlay, model.openOverlay, "the whichkey action must open its overlay")
			assert.False(t, model.whichkeyModel.IsVisible(), "the whichkey card must hide once an action fires")
		})
	}
}

func TestHandleMetatagsLoadedMessageDropsStaleResults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(model *UIModel, trackPath string) metatagsLoadedMessage
	}{
		{
			name: "superseded generation",
			prepare: func(model *UIModel, trackPath string) metatagsLoadedMessage {
				model.metatagsGeneration = 2

				return metatagsLoadedMessage{
					generation: 1,
					state:      uiLibrary,
					trackPath:  trackPath,
					err:        errors.New("read failed"),
				}
			},
		},
		{
			name: "state changed",
			prepare: func(model *UIModel, trackPath string) metatagsLoadedMessage {
				model.playlistModel.Push(*model.library.File[trackPath])
				model.setState(uiPlaylist)
				model.metatagsGeneration = 1

				return metatagsLoadedMessage{
					generation: 1,
					state:      uiLibrary,
					trackPath:  trackPath,
					err:        errors.New("read failed"),
				}
			},
		},
		{
			name: "another overlay is open",
			prepare: func(model *UIModel, trackPath string) metatagsLoadedMessage {
				model.metatagsGeneration = 1
				model.setOpenOverlay(overlayLibraryStats)

				return metatagsLoadedMessage{
					generation: 1,
					state:      uiLibrary,
					trackPath:  trackPath,
					err:        errors.New("read failed"),
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			trackPath := seedMetatagsSelection(t, model)
			message := test.prepare(model, trackPath)

			model.handleMetatagsLoadedMessage(message)

			assert.NotEqual(t, overlayMetatags, model.openOverlay, "a stale read must not open the card")
			renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
			assert.NotContains(
				t,
				renderedNotifications,
				"could not read the metatags",
				"a stale read must not notify",
			)
		})
	}
}

func TestHandleMetatagsLoadedMessageOpensCurrentResult(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := seedMetatagsSelection(t, model)
	model.metatagsGeneration = 1

	model.handleMetatagsLoadedMessage(metatagsLoadedMessage{
		generation: 1,
		state:      uiLibrary,
		trackPath:  trackPath,
		metatags:   audio.Metatags{"TITLE": {"Xtal"}},
	})

	assert.Equal(t, overlayMetatags, model.openOverlay, "the current read must open the card")
}

func TestHandleMetatagsEscapeCancelsEditingWithoutClosingTheOverlay(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := seedMetatagsSelection(t, model)
	openMetatagsCard(model, trackPath, audio.Metatags{"TITLE": {"Xtal"}})

	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.True(t, model.metatagsModel.IsEditing(), "enter on the edit button must start editing")

	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.False(t, model.metatagsModel.IsEditing(), "esc must cancel the edit")
	assert.Equal(t, overlayMetatags, model.openOverlay, "esc must not close the overlay while editing")

	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.Equal(t, overlayNone, model.openOverlay, "esc must close the overlay in display mode")
}

func TestMetatagsSaveRefreshesLibraryCacheAndPlaylist(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	trackPath := copyAudioTestTrack(t, "complete_boa_fool.flac")

	model.library.File[trackPath] = &audio.AudioFile{
		Path:   trackPath,
		Title:  "Fool",
		Artist: "bôa",
		Album:  "Twilight",
	}
	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))
	model.setState(uiLibrary)
	model.playlistModel.Push(*model.library.File[trackPath])
	model.playlistModel.SetPlayingTrack(trackPath)
	openMetatagsCard(model, trackPath, audio.Metatags{"TITLE": {"Fool"}})

	saveCommand := model.handleComponentAction(action.MetatagsSaveAction{
		TrackPath: trackPath,
		Changes:   map[string][]string{"TITLE": {"Edited"}},
	})
	require.NotNil(t, saveCommand)
	require.True(t, model.isMetatagsSaving)

	// a save in flight freezes every key, so the card cannot close while the file is rewritten.
	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.Equal(t, overlayMetatags, model.openOverlay)

	savedMessage := executeCmd(t, saveCommand)
	require.IsType(t, metatagsSavedMessage{}, savedMessage)
	model.Update(savedMessage)

	assert.False(t, model.isMetatagsSaving, "the save result must unfreeze the UI")
	assert.Equal(t, "Edited", model.library.File[trackPath].Title)
	assert.Positive(t, model.library.File[trackPath].SizeBytes)

	playlistRendering := flattenRender(testutil.StripANSI(model.playlistModel.Render(160, 24)))
	assert.Contains(t, playlistRendering, "Edited", "the queue entry must be replaced in place")
	assert.Equal(t, []string{trackPath}, model.playlistModel.QueuePaths(), "the queue must keep its order")

	metatagsRendering := testutil.StripANSI(model.metatagsModel.Render(80, 40))
	assert.Contains(t, metatagsRendering, "Edited", "the open card must show the saved tags")

	notifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, notifications, "saved the metatags of Edited")

	savedProperties, err := audio.LoadMetatags(context.Background(), trackPath)
	require.NoError(t, err)
	assert.Equal(t, []string{"Edited"}, savedProperties["TITLE"])

	_, cacheErr := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "wire_d", "cache.json"))
	require.NoError(t, cacheErr, "the library cache must be rewritten")
}

func TestMetatagsSavePreservesTheCoverCache(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	directory := t.TempDir()

	writeTestCoverPNG(t, directory)

	trackData, err := os.ReadFile(filepath.Join("..", "core", "audio", "testdata", "complete_boa_fool.flac"))
	require.NoError(t, err)
	trackPath := filepath.Join(directory, "complete_boa_fool.flac")
	require.NoError(t, os.WriteFile(trackPath, trackData, 0o644))

	seedCoverTerminal(model)
	model.library.File[trackPath] = &audio.AudioFile{
		Path:   trackPath,
		Title:  "Fool",
		Artist: "bôa",
		Album:  "Twilight",
	}
	model.setState(uiLibrary)
	model.adoptCatalog(audio.BuildCatalog(model.library))
	applyTestCover(t, model)
	generationBeforeSave := model.coverManager.Generation()
	openMetatagsCard(model, trackPath, audio.Metatags{"TITLE": {"Fool"}})

	saveCommand := model.handleComponentAction(action.MetatagsSaveAction{
		TrackPath: trackPath,
		Changes:   map[string][]string{"TITLE": {"Edited"}},
	})
	require.NotNil(t, saveCommand)

	savedMessage := executeCmd(t, saveCommand)
	require.IsType(t, metatagsSavedMessage{}, savedMessage)
	model.Update(savedMessage)

	assert.Equal(
		t,
		generationBeforeSave,
		model.coverManager.Generation(),
		"a metatag save must not reset the cover cache",
	)
}

func TestMetatagsSaveStopsPlaybackAndGoesIdle(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	player := newLivePlayerForTest(t)
	model.player = player

	trackPath := copyAudioTestTrack(t, "complete_boa_fool.flac")
	_, playErr := player.Play(trackPath)
	require.NoError(t, playErr)
	require.True(t, player.HoldsTrack(trackPath))

	model.library.File[trackPath] = &audio.AudioFile{Path: trackPath, Title: "Fool", Artist: "bôa"}
	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))
	model.setState(uiPlaylist)
	model.playlistModel.Push(*model.library.File[trackPath])
	model.playlistModel.SetPlayingTrack(trackPath)
	openMetatagsCard(model, trackPath, audio.Metatags{"TITLE": {"Fool"}})

	saveCommand := model.handleComponentAction(action.MetatagsSaveAction{
		TrackPath: trackPath,
		Changes:   map[string][]string{"TITLE": {"Edited"}},
	})
	require.NotNil(t, saveCommand)
	require.False(t, player.HoldsTrack(trackPath), "the save must release the file before writing")

	_, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.False(t, hasPlayingTrack, "the edited track must not stay marked as playing")
	assert.False(t, player.IsPaused())
	assert.Contains(t, flattenRender(testutil.StripANSI(model.footerModel.Render(80))), "Idle")

	savedMessage := executeCmd(t, saveCommand)
	require.IsType(t, metatagsSavedMessage{}, savedMessage)
	model.Update(savedMessage)

	assert.False(t, model.isMetatagsSaving, "the save result must unfreeze the keys")
	assert.Equal(t, "Edited", model.library.File[trackPath].Title)
	assert.False(t, player.HoldsTrack(trackPath), "the edited track must not resume after the write")
	assert.False(t, player.IsPaused())
	assert.Contains(t, flattenRender(testutil.StripANSI(model.footerModel.Render(80))), "Idle")
}

func TestMetatagsSaveIgnoresASecondSaveWhileInFlight(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.isMetatagsSaving = true

	saveCommand := model.handleComponentAction(action.MetatagsSaveAction{
		TrackPath: "/music/album/01.flac",
		Changes:   map[string][]string{"TITLE": {"Edited"}},
	})

	assert.Nil(t, saveCommand, "a save in flight must swallow a second save action")
}

func TestMetatagsSaveBlockedDuringScanKeepsTheDraft(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := seedMetatagsSelection(t, model)
	openMetatagsCard(model, trackPath, audio.Metatags{"TITLE": {"Xtal"}})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.True(t, model.metatagsModel.IsEditing())

	model.libraryDiscoveryCancel = func() {}

	saveCommand := model.handleComponentAction(action.MetatagsSaveAction{
		TrackPath: trackPath,
		Changes:   map[string][]string{"TITLE": {"Edited"}},
	})

	assert.Nil(t, saveCommand, "a save must not start while a scan is running")
	assert.False(t, model.isMetatagsSaving)
	assert.True(t, model.metatagsModel.IsEditing(), "the rejected save must keep the draft")
	assert.Contains(
		t,
		flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24))),
		"a library scan is running",
	)
}

func TestMetatagsSaveErrorKeepsTheDraft(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := seedMetatagsSelection(t, model)
	openMetatagsCard(model, trackPath, audio.Metatags{"TITLE": {"Xtal"}})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.True(t, model.metatagsModel.IsEditing())
	model.isMetatagsSaving = true

	model.handleMetatagsSavedMessage(metatagsSavedMessage{
		trackPath: trackPath,
		err:       errors.New("write failed"),
	})

	assert.False(t, model.isMetatagsSaving, "the failed save must unfreeze the keys")
	assert.True(t, model.metatagsModel.IsEditing(), "the failed save must keep the draft")
	assert.Equal(t, overlayMetatags, model.openOverlay)
}

func TestMetatagsValidationFailedPushesNotificationsAndReturnsCommand(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	messages := []string{
		"the track number only takes digits x_x",
		"the date must be YYYY, YYYY-MM, or YYYY-MM-DD x_x",
	}
	focusCommand := func() tea.Msg { return "focused" }

	command := model.handleComponentAction(action.MetatagsValidationFailedAction{
		Messages: messages,
		Command:  focusCommand,
	})

	require.NotNil(t, command)
	assert.Equal(t, "focused", command())
	assert.Len(t, model.expireNotificationCmds, len(messages), "every notification queues its expiry")

	rendered := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	for _, message := range messages {
		assert.Contains(t, rendered, message)
	}
}

func TestMetatagsSaveErrorKeepsOtherPlayback(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	playingPath := "/music/other.flac"
	model.playlistModel.Push(audio.AudioFile{Path: playingPath, Title: "Other"})
	model.playlistModel.SetPlayingTrack(playingPath)
	model.isMetatagsSaving = true

	model.handleMetatagsSavedMessage(metatagsSavedMessage{
		trackPath: "/music/album/01.flac",
		err:       errors.New("write failed"),
	})

	assert.False(t, model.isMetatagsSaving)
	actualPath, stillPlaying := model.playlistModel.PlayingTrackPath()
	assert.True(t, stillPlaying, "a failed write of another track must keep the queue's playback state")
	assert.Equal(t, playingPath, actualPath)
	assert.Contains(
		t,
		flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24))),
		"could not save the metatags",
	)
}

func TestMetatagsSaveCanceledContextIsSilent(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.isMetatagsSaving = true

	model.handleMetatagsSavedMessage(metatagsSavedMessage{
		trackPath: "/music/album/01.flac",
		err:       context.Canceled,
	})

	assert.False(t, model.isMetatagsSaving)
	assert.NotContains(
		t,
		flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24))),
		"could not save the metatags",
		"a canceled save must not notify",
	)
}

func TestHandleMusicBrainzMetatagsActionRequiresMetatagsOverlay(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.musicBrainzMetatagsCancel = func() { t.Error("the previous lookup must not be canceled outside the metatags overlay") }
	model.musicBrainzMetatagsGeneration = 4

	command := model.handleMusicBrainzMetatagsAction()

	assert.Nil(t, command)
	assert.Equal(t, uint64(4), model.musicBrainzMetatagsGeneration)
	require.NotNil(t, model.musicBrainzMetatagsCancel)
}

func TestHandleMusicBrainzMetatagsActionInvalidatesPreviousLookup(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := seedMetatagsSelection(t, model)
	openMetatagsCard(model, trackPath, musicBrainzTestMetatags())

	cancelCalls := 0
	model.musicBrainzMetatagsCancel = func() { cancelCalls++ }
	model.musicBrainzMetatagsGeneration = 2

	command := model.handleMusicBrainzMetatagsAction()

	require.NotNil(t, command)
	assert.Equal(t, 1, cancelCalls)
	assert.Nil(t, model.musicBrainzMetatagsCancel)
	assert.Equal(t, uint64(3), model.musicBrainzMetatagsGeneration)
}

func TestMusicBrainzMetatagsStartCommandCarriesProgressAndResult(t *testing.T) {
	t.Parallel()

	requestContext, cancel := context.WithCancel(context.Background())
	cancel()

	metatags := musicBrainzTestMetatags()
	musicBrainzClient := musicbrainzapi.New(nil)
	musicBrainzClient.Configure(config.Defaults().Metatag.MusicBrainzURL, "", "")
	startCommand := musicBrainzMetatagsStartCommand(
		requestContext,
		3,
		"/music/track.flac",
		musicBrainzClient,
		metatags,
		4,
	)

	message := executeCmd(t, startCommand)
	startMessage, ok := message.(musicBrainzMetatagsStartMessage)
	require.True(t, ok, "cmd produced %T, want musicBrainzMetatagsStartMessage", message)

	assert.Equal(t, uint64(3), startMessage.generation)
	assert.Equal(t, "/music/track.flac", startMessage.trackPath)
	assert.Equal(t, metatags, startMessage.metatags)
	require.NotNil(t, startMessage.lookupCancel)
	require.NotNil(t, startMessage.progress)
	assert.Equal(t, 8, startMessage.progress.Total())
	assert.NotNil(t, startMessage.result)

	resultMessage := executeCmd(t, waitForMusicBrainzMetatagsResultCommand(startMessage.result))
	result, ok := resultMessage.(musicBrainzMetatagsResultMessage)
	require.True(t, ok, "waiter produced %T, want musicBrainzMetatagsResultMessage", resultMessage)
	assert.Equal(t, uint64(3), result.generation)
	assert.Equal(t, "/music/track.flac", result.trackPath)
	assert.ErrorIs(t, result.err, context.Canceled)
}

func TestHandleMusicBrainzMetatagsStartMessageOpensLoadingOverlay(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	metatags := musicBrainzTestMetatags()
	openMetatagsCard(model, trackPath, metatags)
	model.musicBrainzMetatagsGeneration = 2

	progress := musicbrainzapi.NewLookupProgress(5)
	progress.SetAttempt(2)
	resultChannel := make(chan musicBrainzMetatagsResultMessage, 1)
	cancelCalls := 0

	command := model.handleMusicBrainzMetatagsStartMessage(musicBrainzMetatagsStartMessage{
		progress:     progress,
		result:       resultChannel,
		lookupCancel: func() { cancelCalls++ },
		generation:   2,
		trackPath:    trackPath,
		metatags:     metatags,
	})

	require.NotNil(t, command)
	assert.Zero(t, cancelCalls)
	assert.Equal(t, overlayMusicBrainz, model.openOverlay)
	assert.NotNil(t, model.musicBrainzMetatagsCancel)
	assert.Equal(t, trackPath, model.musicBrainzModel.TrackPath())

	rendered := testutil.StripANSI(model.musicBrainzModel.Render(80, 24))
	assert.Contains(t, rendered, "querying MusicBrainz... (2/10)")
}

func TestHandleMusicBrainzMetatagsStartMessageDropsStaleStarts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(model *UIModel, trackPath string)
		message func(trackPath string, cancel func()) musicBrainzMetatagsStartMessage
	}{
		{
			name:    "wrong generation",
			prepare: func(model *UIModel, _ string) { model.musicBrainzMetatagsGeneration = 2 },
			message: func(trackPath string, cancel func()) musicBrainzMetatagsStartMessage {
				return musicBrainzMetatagsStartMessage{
					result:       make(chan musicBrainzMetatagsResultMessage, 1),
					lookupCancel: cancel,
					generation:   1,
					trackPath:    trackPath,
				}
			},
		},
		{
			name: "overlay is not metatags",
			prepare: func(model *UIModel, _ string) {
				model.musicBrainzMetatagsGeneration = 1
				model.setOpenOverlay(overlayLibraryStats)
			},
			message: func(trackPath string, cancel func()) musicBrainzMetatagsStartMessage {
				return musicBrainzMetatagsStartMessage{
					result:       make(chan musicBrainzMetatagsResultMessage, 1),
					lookupCancel: cancel,
					generation:   1,
					trackPath:    trackPath,
				}
			},
		},
		{
			name:    "track path changed",
			prepare: func(model *UIModel, _ string) { model.musicBrainzMetatagsGeneration = 1 },
			message: func(_ string, cancel func()) musicBrainzMetatagsStartMessage {
				return musicBrainzMetatagsStartMessage{
					result:       make(chan musicBrainzMetatagsResultMessage, 1),
					lookupCancel: cancel,
					generation:   1,
					trackPath:    "/music/other.flac",
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			trackPath := "/music/test track.flac"
			openMetatagsCard(model, trackPath, musicBrainzTestMetatags())
			test.prepare(model, trackPath)

			cancelCalls := 0
			command := model.handleMusicBrainzMetatagsStartMessage(test.message(trackPath, func() { cancelCalls++ }))

			assert.Nil(t, command)
			assert.Equal(t, 1, cancelCalls)
			assert.Nil(t, model.musicBrainzMetatagsCancel)
			assert.NotEqual(t, overlayMusicBrainz, model.openOverlay)
			assert.Empty(t, model.musicBrainzModel.TrackPath())
		})
	}
}

func TestHandleMusicBrainzMetatagsResultMessageDropsStaleOrMismatched(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		prepare func(model *UIModel, trackPath string)
		message func(trackPath string) musicBrainzMetatagsResultMessage
	}{
		{
			name: "wrong generation",
			prepare: func(model *UIModel, _ string) {
				model.musicBrainzMetatagsGeneration = 2
			},
			message: func(trackPath string) musicBrainzMetatagsResultMessage {
				return musicBrainzMetatagsResultMessage{
					generation: 1,
					trackPath:  trackPath,
					metadata:   musicBrainzTestMetadata(),
				}
			},
		},
		{
			name: "overlay is not musicbrainz",
			prepare: func(model *UIModel, _ string) {
				model.openOverlay = overlayMetatags
			},
			message: func(trackPath string) musicBrainzMetatagsResultMessage {
				return musicBrainzMetatagsResultMessage{
					generation: 1,
					trackPath:  trackPath,
					metadata:   musicBrainzTestMetadata(),
				}
			},
		},
		{
			name:    "track path mismatch",
			prepare: func(*UIModel, string) {},
			message: func(string) musicBrainzMetatagsResultMessage {
				return musicBrainzMetatagsResultMessage{
					generation: 1,
					trackPath:  "/music/other.flac",
					metadata:   musicBrainzTestMetadata(),
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			trackPath := "/music/test track.flac"
			cancelCalls := openMusicBrainzLoadingOverlay(model, trackPath, musicBrainzTestMetatags())
			test.prepare(model, trackPath)

			model.handleMusicBrainzMetatagsResultMessage(test.message(trackPath))

			assert.Zero(t, *cancelCalls, "a dropped result must not cancel the active lookup")
			assert.NotNil(t, model.musicBrainzMetatagsCancel)
			assert.Equal(t, trackPath, model.musicBrainzModel.TrackPath())
			renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
			assert.Empty(t, renderedNotifications)
		})
	}
}

func TestHandleMusicBrainzMetatagsResultMessageShowsReview(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	cancelCalls := openMusicBrainzLoadingOverlay(model, trackPath, musicBrainzTestMetatags())

	model.handleMusicBrainzMetatagsResultMessage(musicBrainzMetatagsResultMessage{
		generation: 1,
		trackPath:  trackPath,
		metadata:   musicBrainzTestMetadata(),
	})

	assert.Equal(t, 1, *cancelCalls)
	assert.Nil(t, model.musicBrainzMetatagsCancel)
	assert.Equal(t, overlayMusicBrainz, model.openOverlay)

	rendered := testutil.StripANSI(model.musicBrainzModel.Render(80, 40))
	assert.Contains(t, rendered, "Old Title")
	assert.Contains(t, rendered, "Xtal")
	assert.Contains(t, rendered, "Selected Ambient Works 85-92")
	assert.Contains(t, rendered, "apply")
	assert.Contains(t, rendered, "cancel")
}

func TestHandleMusicBrainzMetatagsResultWithoutChangesReturnsToMetatags(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	metatags := musicBrainzTestMetatags()
	cancelCalls := openMusicBrainzLoadingOverlay(model, trackPath, metatags)

	model.handleMusicBrainzMetatagsResultMessage(musicBrainzMetatagsResultMessage{
		generation: 1,
		trackPath:  trackPath,
		metadata: musicbrainzapi.TrackMetadata{
			Title:  "Old Title",
			Album:  "Old Album",
			Artist: "Aphex Twin",
		},
	})

	assert.Equal(t, 1, *cancelCalls)
	assert.Nil(t, model.musicBrainzMetatagsCancel)
	assert.Equal(t, overlayMetatags, model.openOverlay)
	assert.Empty(t, model.musicBrainzModel.TrackPath())
	notifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, notifications, "MusicBrainz proposed no metatag changes")
}

func TestHandleMusicBrainzMetatagsResultMessageErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		err             error
		wantSubstring   string
		wantNoNotifySub string
	}{
		{
			name:            "canceled context is silent",
			err:             context.Canceled,
			wantNoNotifySub: "MusicBrainz",
		},
		{
			name:          "ambiguous match notifies",
			err:           musicbrainzapi.ErrAmbiguous,
			wantSubstring: "candidate",
		},
		{
			name:          "no match notifies",
			err:           musicbrainzapi.ErrNoMatch,
			wantSubstring: "no MusicBrainz match found",
		},
		{
			name:          "unavailable notifies",
			err:           musicbrainzapi.ErrUnavailable,
			wantSubstring: "MusicBrainz is throttling",
		},
		{
			name:          "unavailable error type notifies",
			err:           &musicbrainzapi.UnavailableError{Status: "503 Service Unavailable"},
			wantSubstring: "MusicBrainz is throttling",
		},
		{
			name:          "generic error notifies",
			err:           errors.New("boom"),
			wantSubstring: "could not query MusicBrainz x_x: boom",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			trackPath := "/music/test track.flac"
			cancelCalls := openMusicBrainzLoadingOverlay(model, trackPath, musicBrainzTestMetatags())

			model.handleMusicBrainzMetatagsResultMessage(musicBrainzMetatagsResultMessage{
				generation: 1,
				trackPath:  trackPath,
				err:        test.err,
			})

			assert.Equal(t, 1, *cancelCalls)
			assert.Nil(t, model.musicBrainzMetatagsCancel)
			assert.Equal(t, overlayMetatags, model.openOverlay)
			assert.Empty(t, model.musicBrainzModel.TrackPath())

			notifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
			if test.wantSubstring != "" {
				assert.Contains(t, notifications, test.wantSubstring)
			}
			if test.wantNoNotifySub != "" {
				assert.NotContains(t, notifications, test.wantNoNotifySub)
			}
		})
	}
}

func TestHandleMusicBrainzMetatagsCancelAction(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	cancelCalls := openMusicBrainzLoadingOverlay(model, trackPath, musicBrainzTestMetatags())

	command := model.handleMusicBrainzMetatagsCancelAction()

	assert.Nil(t, command)
	assert.Equal(t, 1, *cancelCalls)
	assert.Nil(t, model.musicBrainzMetatagsCancel)
	assert.Equal(t, uint64(2), model.musicBrainzMetatagsGeneration)
	assert.Equal(t, overlayMetatags, model.openOverlay)
	assert.Empty(t, model.musicBrainzModel.TrackPath())
}

func TestMusicBrainzEscapeReturnsToMetatags(t *testing.T) {
	t.Parallel()

	t.Run("loading mode cancels lookup", func(t *testing.T) {
		t.Parallel()

		model := newTestUI(t)
		model.setState(uiLibrary)
		trackPath := "/music/test track.flac"
		cancelCalls := openMusicBrainzLoadingOverlay(model, trackPath, musicBrainzTestMetatags())

		model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

		assert.Equal(t, 1, *cancelCalls)
		assert.Equal(t, overlayMetatags, model.openOverlay)
		assert.Empty(t, model.musicBrainzModel.TrackPath())
	})

	t.Run("review mode returns to metatags", func(t *testing.T) {
		t.Parallel()

		model := newTestUI(t)
		model.setState(uiLibrary)
		trackPath := "/music/test track.flac"
		openMusicBrainzReviewOverlay(t, model, trackPath, musicBrainzTestMetatags(), musicBrainzTestMetadata())

		model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

		assert.Equal(t, overlayMetatags, model.openOverlay)
		assert.Empty(t, model.musicBrainzModel.TrackPath())
	})
}

func TestMusicBrainzOverlayConsumesKeys(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	openMusicBrainzReviewOverlay(t, model, trackPath, musicBrainzTestMetatags(), musicBrainzTestMetadata())
	model.setState(uiLibrary)

	model.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	model.Update(tea.KeyPressMsg{Code: ' ', Text: " "})

	assert.Equal(t, uiLibrary, model.state)
	assert.False(t, model.whichkeyModel.IsVisible())
	assert.Equal(t, overlayMusicBrainz, model.openOverlay)
}

func TestCloseMetatagsInvalidatesPendingLookup(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	trackPath := "/music/test track.flac"
	openMetatagsCard(model, trackPath, musicBrainzTestMetatags())
	model.musicBrainzMetatagsGeneration = 1
	cancelCalls := 0
	model.musicBrainzMetatagsCancel = func() { cancelCalls++ }

	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.Equal(t, 1, cancelCalls)
	assert.Equal(t, uint64(2), model.musicBrainzMetatagsGeneration)
	assert.Equal(t, overlayNone, model.openOverlay)

	staleCancelCalls := 0
	model.handleMusicBrainzMetatagsStartMessage(musicBrainzMetatagsStartMessage{
		result:       make(chan musicBrainzMetatagsResultMessage, 1),
		lookupCancel: func() { staleCancelCalls++ },
		generation:   1,
		trackPath:    trackPath,
		metatags:     musicBrainzTestMetatags(),
	})

	assert.Equal(t, 1, staleCancelCalls)
	assert.Equal(t, overlayNone, model.openOverlay)
}

func TestQuitCancelsMusicBrainzLookup(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	cancelCalls := openMusicBrainzLoadingOverlay(model, trackPath, musicBrainzTestMetatags())

	_, command := model.Update(tea.KeyPressMsg{Mod: tea.ModCtrl, Code: 'd'})

	require.True(t, isTeaQuit(command))
	assert.Equal(t, 1, *cancelCalls)
	assert.Nil(t, model.musicBrainzMetatagsCancel)
}

func TestMetatagsSavedIgnoresMismatchedMusicBrainzTrack(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	openMusicBrainzReviewOverlay(t, model, trackPath, musicBrainzTestMetatags(), musicBrainzTestMetadata())

	model.handleMetatagsSavedMessage(metatagsSavedMessage{
		trackPath: "/music/other.flac",
		metatags:  audio.Metatags{"TITLE": {"Other"}},
		audioFile: &audio.AudioFile{Path: "/music/other.flac", Title: "Other"},
	})

	assert.Equal(t, overlayMusicBrainz, model.openOverlay)
	assert.Equal(t, trackPath, model.musicBrainzModel.TrackPath())
	assert.Equal(t, trackPath, model.metatagsModel.TrackPath())
}

func TestUpdateRoutesSpinnerTickToMusicBrainz(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/test track.flac"
	openMusicBrainzLoadingOverlay(model, trackPath, musicBrainzTestMetatags())

	tick := executeCmd(t, model.musicBrainzModel.StartSpinnerTick())
	_, command := model.Update(tick)
	assert.NotNil(t, command, "a spinner tick while loading must re-arm the spinner")

	openMusicBrainzReviewOverlay(t, model, trackPath, musicBrainzTestMetatags(), musicBrainzTestMetadata())
	tick = executeCmd(t, model.musicBrainzModel.StartSpinnerTick())
	_, command = model.Update(tick)
	assert.Nil(t, command, "a spinner tick outside loading mode must not be answered")
}

func TestSetOpenOverlayFogsCover(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedCoverTerminal(model)
	seedLibraryCoverContent(t, model)
	applyTestCover(t, model)

	unfogged := testutil.StripANSI(model.libraryModel.Render(model.windowWidth, model.contentHeight()))
	require.Contains(t, unfogged, string(kitty.Placeholder), "the cover must render before an overlay opens")

	// opening a view overlay pushes the fog state into the library view.
	model.setOpenOverlay(overlayLibraryStats)

	fogged := testutil.StripANSI(model.libraryModel.Render(model.windowWidth, model.contentHeight()))
	assert.NotContains(t, fogged, string(kitty.Placeholder), "the cover must be dropped while an overlay fogs the base")

	// closing the overlay restores the cover cells.
	model.setOpenOverlay(overlayNone)
	assert.Contains(
		t,
		testutil.StripANSI(model.libraryModel.Render(model.windowWidth, model.contentHeight())),
		string(kitty.Placeholder),
	)
}

func TestHandleKeyPressMsgOverlayResizeDoesNotPanic(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.openOverlay = overlayLibraryStats

	model.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	require.NotPanics(t, func() { model.View() }, "resizing while an overlay is open must not panic")
	assert.Equal(t, overlayLibraryStats, model.openOverlay, "the overlay must survive a resize")
}

func TestHandleKeyPressMsgDialogStacksOverOverlay(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	model.openOverlay = overlayLibraryStats

	// a dialog opened while the overlay is up consumes keys first.
	model.handleComponentAction(action.OpenConfirmDialogAction{
		Text:          "question?",
		ConfirmAction: action.DiscoverLibraryFullAction{},
	})
	time.Sleep(dialog.KeyGraceQuietPeriod + dialogKeyGraceTestMargin)

	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.False(t, model.dialogModel.IsOpen(), "escape must close the stacked dialog")
	assert.Equal(t, overlayLibraryStats, model.openOverlay, "the overlay must survive the dialog's close")
}

func TestDiscoverFilesStartCommandAsync(t *testing.T) {
	t.Parallel()

	libraryDir := t.TempDir()
	plantAudioFiles(t, libraryDir, 5)

	contextForDiscovery, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	startCommand := discoverFilesStartCommand(contextForDiscovery, 1, []string{libraryDir}, audio.NewLibrary(), false)
	startMessage := executeCmd(t, startCommand).(discoverFilesStartMessage)

	// The start message carries its own progress reporter, and the discovery goroutine reports into it.
	progress := startMessage.progress
	deadline := time.After(3 * time.Second)
	for {
		if progress.DiscoveryDone() && progress.DiscoveredCount() == 5 {
			break
		}

		select {
		case <-deadline:
			t.Fatalf(
				"timed out waiting for discovery: discovered=%d done=%v",
				progress.DiscoveredCount(),
				progress.DiscoveryDone(),
			)
		default:
			runtime.Gosched()
		}
	}

	tickedModel := newTestUI(t)
	tickedModel.libraryDiscoveryGeneration = 1
	tickedModel.libraryStatsModel.StartDiscovery()
	tickedModel.libraryDiscoveryCancel = func() {}

	_, command := tickedModel.Update(discoveryProgressTickMessage{progress: progress, generation: 1})

	require.NotNil(t, command, "tick should re-arm while the discovery is current")
	assert.Equal(t, 5, tickedModel.libraryStatsModel.DiscoveredFilesCount(), "tick should surface the discovered count")
}

func TestParseFilesMetatagStartCommandAsync(t *testing.T) {
	t.Parallel()

	files := []*audio.AudioFile{{Path: "/this/path/does/not/exist.flac"}}

	parseContext, parseCancel := context.WithCancel(context.Background())
	t.Cleanup(parseCancel)

	startCommand := parseFilesMetatagStartCommand(
		parseContext,
		1,
		audio.NewLibrary(),
		files,
		audio.NewDiscoveryProgress(),
	)

	message := executeCmd(t, startCommand)
	startMessage, ok := message.(metatagParseStartMessage)
	require.True(t, ok, "cmd produced %T, want metatagParseStartMessage", message)

	require.NotNil(t, startMessage.progress)
	assert.Equal(t, uint64(1), startMessage.generation)

	// The parse goroutine reports into the start message's progress reporter.
	deadline := time.After(3 * time.Second)
	for {
		if startMessage.progress.ParsedCount() == 1 {
			break
		}

		select {
		case <-deadline:
			t.Fatalf("timed out waiting for parse: parsed=%d", startMessage.progress.ParsedCount())
		default:
			runtime.Gosched()
		}
	}

	assert.Equal(t, 1, startMessage.progress.ParsedCount(), "failed parses should still count as attempted")
}

func TestHandleMetatagParseStartMessage(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 4
	model.libraryStatsModel.StartDiscovery()

	_, command := model.Update(metatagParseStartMessage{
		progress:   audio.NewDiscoveryProgress(),
		generation: 4,
	})

	require.NotNil(t, command, "returned cmd = nil, want the progress tick cmd")
}

func TestHandleMetatagParseStartMessageStaleGeneration(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10
	model.libraryStatsModel.StartDiscovery()

	_, command := model.Update(metatagParseStartMessage{
		progress:   audio.NewDiscoveryProgress(),
		generation: 5,
	})

	assert.Nil(t, command, "stale parse start should be rejected")
	assert.Equal(t, uint64(10), model.libraryDiscoveryGeneration, "stale parse start moved the generation")
}

func TestHandleDiscoverFilesResultMessageNewOnlyParsesUntaggedOnly(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10

	library := audio.NewLibrary()
	library.Add("/untagged.flac", 1)
	library.Add("/parsed.flac", 1)
	library.File["/parsed.flac"].Title = "Fool"
	library.File["/parsed.flac"].Artist = "bôa"

	discoveredProgress := audio.NewDiscoveryProgress()
	discoveredProgress.AddDiscovered(1)

	_, command := model.Update(discoverFilesResultMessage{
		library:    library,
		progress:   discoveredProgress,
		err:        nil,
		generation: 10,
		onlyNew:    true,
	})

	require.NotNil(t, command, "returned cmd should be the next-step parse cmd")
	assert.Equal(t, 1, discoveredProgress.DiscoveredCount())

	// The parse start message must carry only the untagged snapshot, not the whole library.
	parseStart := executeCmd(t, command).(metatagParseStartMessage)
	require.NotNil(t, parseStart.progress)
	assert.Equal(t, uint64(10), parseStart.generation)
}

func TestHandleDiscoverFilesResultMessageNewOnlyNothingFound(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10
	model.libraryDiscoveryCancel = func() {}

	_, command := model.Update(discoverFilesResultMessage{
		library:    audio.NewLibrary(),
		progress:   audio.NewDiscoveryProgress(),
		err:        nil,
		generation: 10,
		onlyNew:    true,
	})

	// The only cmd is the notification expiry tick.
	require.NotNil(t, command, "expected the notification expiry cmd")
	assert.True(
		t,
		model.notificationModel.HasActiveNotifications(),
		"expected a notification when a new-only scan finds nothing",
	)
}

func TestHandleDiscoverFilesResultMessageFullNothingFoundNotifies(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10
	model.libraryDiscoveryCancel = func() {}

	_, command := model.Update(discoverFilesResultMessage{
		library:    audio.NewLibrary(),
		progress:   audio.NewDiscoveryProgress(),
		err:        nil,
		generation: 10,
		onlyNew:    false,
	})

	assert.Nil(t, command, "a full scan finding nothing should push no notification cmd")
}

func TestHandleMetatagParseResultMessageSuccess(t *testing.T) {
	isolateConfigHome(t)

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 4
	model.libraryStatsModel.StartDiscovery()
	model.libraryStatsModel.SetProgress(testutil.NewDiscoveryProgress(7, 7, true))
	model.libraryDiscoveryCancel = func() {}

	command := model.handleMetatagParseResultMessage(metatagParseResultMessage{
		library:     model.library,
		parsedCount: 0,
		generation:  4,
	})

	assert.Nil(t, command)
	assert.Nil(t, model.libraryDiscoveryCancel, "discoveryCancel = non-nil, want nil after result")

	// Success notification pushed.
	assert.True(
		t,
		model.notificationModel.HasActiveNotifications(),
		"expected an active notification after discovery success",
	)

	// The catalog is rebuilt synchronously in the handler.
	assert.Empty(t, model.libraryModel.Catalog().Artists, "no files were parsed, the catalog should stay empty")

	populatedLibrary := audio.NewLibrary()
	populatedLibrary.Add("/some/path.flac", 1)
	populatedLibrary.Add("/other/path.flac", 1)
	populatedLibrary.File["/some/path.flac"].Artist = "bôa"
	model.library = populatedLibrary

	// The notification must report the parse's own count, which on a new-only scan is a library subset.
	model.handleMetatagParseResultMessage(metatagParseResultMessage{
		library:     populatedLibrary,
		parsedCount: 1,
		generation:  4,
	})

	assert.Len(t, model.libraryModel.Catalog().Artists, 2, "expected the catalog rebuilt on the adopted files")

	renderedNotifications := testutil.StripANSI(model.notificationModel.Render(80, 24))
	assert.Contains(t, renderedNotifications, "1 files have been discovered")
	assert.NotContains(t, renderedNotifications, "2 files have been discovered")
}

// TestHandleMetatagParseResultMessageErrorPreservesLibrary asserts a failed pipeline never touches the current library:
// the fresh library discovered into is dropped, and the previously loaded entries stay intact.
func TestHandleMetatagParseResultMessageErrorPreservesLibrary(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 4
	model.libraryStatsModel.StartDiscovery()
	model.libraryDiscoveryCancel = func() {}

	model.library.Add("/kept.flac", 1)
	model.library.File["/kept.flac"].Artist = "bôa"

	model.handleMetatagParseResultMessage(metatagParseResultMessage{
		library:    audio.NewLibrary(),
		err:        context.Canceled,
		generation: 4,
	})

	assert.Len(t, model.library.File, 1, "failed parse must not wipe the current library")
}

// TestHandleMetatagParseResultMessageSuccessAdoptsFreshLibrary asserts a successful pipeline adopts the fresh library's
// maps into the shared library.
func TestHandleMetatagParseResultMessageSuccessAdoptsFreshLibrary(t *testing.T) {
	isolateConfigHome(t)

	seededLibrary := audio.NewLibrary()

	model := newTestUI(t)
	model.library = seededLibrary
	model.libraryDiscoveryGeneration = 4
	model.libraryStatsModel.StartDiscovery()
	model.libraryDiscoveryCancel = func() {}

	freshLibrary := audio.NewLibrary()
	freshLibrary.Add("/new/path.flac", 1)
	freshLibrary.File["/new/path.flac"].Artist = "bôa"

	model.handleMetatagParseResultMessage(metatagParseResultMessage{
		library:     freshLibrary,
		parsedCount: 1,
		generation:  4,
	})

	assert.Same(t, seededLibrary, model.library, "the shared library pointer must be preserved")
	assert.Len(t, model.library.File, 1, "the fresh library's files should be adopted into the shared library")
	assert.Len(t, model.libraryModel.Catalog().Artists, 1, "the catalog should be rebuilt on the adopted files")
}

// TestDiscoverLibraryFullActionDoesNotResetLibrary asserts the full-scan action leaves the current library untouched,
// discovering into a fresh library instead.
func TestDiscoverLibraryFullActionDoesNotResetLibrary(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 2
	model.library.Add("/kept.flac", 1)

	command := model.handleComponentAction(action.DiscoverLibraryFullAction{})

	require.NotNil(t, command, "full scan should return the discovery start cmd")

	// The new library must be a fresh one, not the model's own pointer.
	startMessage := executeCmd(t, command).(discoverFilesStartMessage)
	require.NotNil(t, startMessage)

	model.libraryDiscoveryCancel = func() {}
	result := executeCmd(t, func() tea.Msg { return <-startMessage.result }).(discoverFilesResultMessage)
	assert.NotSame(t, model.library, result.library, "discovery must not run against the live library")
	assert.Len(t, model.library.File, 1, "starting a full scan must not wipe the current library")
}

// TestDiscoverLibraryNewActionSeedsOwnedRecords asserts the incremental scan's seed library holds value copies of the
// live library's records.
func TestDiscoverLibraryNewActionSeedsOwnedRecords(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 2
	model.library.Add("/kept.flac", 1)
	model.library.File["/kept.flac"].Artist = "bôa"
	model.library.File["/kept.flac"].Title = "twilight"

	command := model.handleComponentAction(action.DiscoverLibraryNewAction{})

	require.NotNil(t, command, "incremental scan should return the discovery start cmd")

	startMessage := executeCmd(t, command).(discoverFilesStartMessage)
	require.NotNil(t, startMessage)

	model.libraryDiscoveryCancel = func() {}
	result := executeCmd(t, func() tea.Msg { return <-startMessage.result }).(discoverFilesResultMessage)
	require.Len(t, result.library.File, 1, "the fresh library should be seeded with the current files")

	// Simulate ParseFiles mutating the fresh records in place, as a failed parse would have left them.
	freshRecord := result.library.File["/kept.flac"]
	assert.NotSame(
		t,
		model.library.File["/kept.flac"],
		freshRecord,
		"seed records must be copies, not shared pointers",
	)
	freshRecord.Artist = "half-mutated"

	assert.Equal(
		t,
		"bôa",
		model.library.File["/kept.flac"].Artist,
		"a failed parse must not mutate the live library's records",
	)
}

func TestHandleMetatagParseResultMessageStaleGeneration(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10
	model.libraryStatsModel.StartDiscovery()
	model.libraryStatsModel.SetProgress(testutil.NewDiscoveryProgress(7, 7, true))
	model.libraryDiscoveryCancel = func() {}

	command := model.handleMetatagParseResultMessage(metatagParseResultMessage{
		generation: 5,
	})

	assert.Nil(t, command)
	assert.NotNil(t, model.libraryDiscoveryCancel, "stale result cleared discoveryCancel")

	rendered := testutil.StripANSI(model.libraryStatsModel.Render(80, 40))
	assert.Contains(t, rendered, "audio files", "stale result should not clear discovery state")
}

func TestHandleMetatagParseResultMessageError(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 4
	model.libraryStatsModel.StartDiscovery()
	model.libraryDiscoveryCancel = func() {}

	initialLogCount := len(model.logger.Logs())

	command := model.handleMetatagParseResultMessage(metatagParseResultMessage{
		err:        context.Canceled,
		generation: 4,
	})

	assert.Nil(t, command)
	assert.Len(t, model.logger.Logs(), initialLogCount, "cancellation should not log an error")
}

func TestHandleDiscoverFilesResultMessageKeepsParseActiveUntilDone(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10
	model.libraryStatsModel.StartDiscovery()
	sharedProgress := testutil.NewDiscoveryProgress(3, 0, false)
	model.libraryStatsModel.SetProgress(sharedProgress)

	library := audio.NewLibrary()
	library.Add("/this/path/does/not/exist.flac", 0)

	_, command := model.Update(discoverFilesResultMessage{
		library:    library,
		progress:   sharedProgress,
		err:        nil,
		generation: 10,
	})

	require.NotNil(t, command, "returned cmd should be the metatag parse start cmd")

	require.NotNil(t, model.libraryDiscoveryCancel, "discoveryCancel = nil, want the parse cancel func before dispatch")
	assert.Equal(
		t,
		uint64(10),
		model.libraryDiscoveryGeneration,
		"the parse phase continues under the pipeline's generation",
	)

	// The parse start message re-arms the tick chain and flips the status to the found+parsing pair.
	_, command = model.Update(metatagParseStartMessage{
		progress:   sharedProgress,
		generation: 10,
	})
	require.NotNil(t, command, "returned cmd = nil, want the progress tick cmd")

	rendered := testutil.StripANSI(model.libraryStatsModel.Render(80, 40))

	assert.Contains(t, rendered, "3 audio files have been found", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "parsing 0/3 files", "render output:\n%s", rendered)
}

func TestHandleDiscoverFilesResultMessageDoesNotLogErrors(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.libraryDiscoveryGeneration = 10
	model.libraryStatsModel.StartDiscovery()

	_, command := model.Update(discoverFilesResultMessage{
		library:    nil,
		progress:   audio.NewDiscoveryProgress(),
		err:        context.Canceled,
		generation: 10,
	})

	assert.Nil(t, command)
	assert.Empty(t, model.logger.Logs(), "cancellation should not log an error")
}

// seedLibraryTrack inserts a track into the test model's library, keyed by path.
func seedLibraryTrack(model *UIModel, path string) {
	model.library.File[path] = &audio.AudioFile{
		Path:   path,
		Title:  "title of " + path,
		Artist: "artist",
		Album:  "album",
	}
}

// newLivePlayerForTest attaches a real mute player to the speaker.
func newLivePlayerForTest(t *testing.T) *audio.Player {
	t.Helper()

	player := audio.StartPlayer(context.Background())
	if playerError := player.Err(); playerError != nil {
		t.Skipf("no audio device in this environment: %v", playerError)
	}

	t.Cleanup(player.Close)

	return player
}

func TestHandleEnqueueTrackAction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		seedLibrary     bool
		seedQueuePath   string
		wantQueued      int
		wantLastMessage string
	}{
		{
			name:            "unknown track reports and queues nothing",
			seedLibrary:     false,
			wantQueued:      0,
			wantLastMessage: "the track under the cursor is not in the library w_w",
		},
		{
			name:            "known track queues and reports",
			seedLibrary:     true,
			wantQueued:      1,
			wantLastMessage: "queued title of /track.flac",
		},
		{
			name:            "already queued track reports the duplicate",
			seedLibrary:     true,
			seedQueuePath:   "/track.flac",
			wantQueued:      1,
			wantLastMessage: "title of /track.flac is already in the queue",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)

			if test.seedLibrary {
				seedLibraryTrack(model, "/track.flac")
			}
			if test.seedQueuePath != "" {
				seedLibraryTrack(model, test.seedQueuePath)
				model.playlistModel.Push(audio.AudioFile{Path: test.seedQueuePath})
			}

			model.handlePlaylistEnqueueAction(trackTarget("/track.flac"), false)

			queuedPath, hasQueuedTrack := model.playlistModel.FirstTrackPath()
			if test.wantQueued == 0 {
				assert.False(t, hasQueuedTrack, "the queue must stay empty")
			} else {
				require.True(t, hasQueuedTrack)
				assert.Equal(t, "/track.flac", queuedPath)
			}

			assert.True(
				t,
				model.notificationModel.HasActiveNotifications(),
				"the action must report through a notification",
			)

			renderedNotifications := model.notificationModel.Render(80, 24)
			assert.Contains(t, flattenRender(testutil.StripANSI(renderedNotifications)), test.wantLastMessage)
		})
	}
}

func TestHandleEnqueueAlbumActionFromLibrary(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	// a library built through the catalog: two tracks of one album, the album key joins artist and album name.
	for _, path := range []string{"/music/album/01.flac", "/music/album/02.flac"} {
		model.library.File[path] = &audio.AudioFile{
			Path:   path,
			Title:  "track " + path,
			Artist: "artist a",
			Album:  "album x",
		}
	}
	catalog := audio.BuildCatalog(model.library)
	model.libraryModel.SetCatalog(catalog)
	require.Len(t, catalog.Albums, 1)
	albumKey := catalog.Albums[0].Key

	// queue the album, then requeue the same one: the second pass reports the partial reject.
	model.handlePlaylistEnqueueAction(albumTarget(albumKey), false)

	queuedPath, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	require.True(t, hasQueuedTrack, "a library album must enqueue")
	assert.Equal(t, "/music/album/01.flac", queuedPath)

	model.handlePlaylistEnqueueAction(albumTarget(albumKey), false)
	flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(
		t,
		flattened,
		"every track from album x is already in the queue",
		"the requeue must be rejected wholesale, notifications: %s",
		flattened,
	)
}

func TestHandleEnqueueUnknownAlbumAction(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	model.handlePlaylistEnqueueAction(albumTarget("gone artist/album gone"), false)

	_, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	assert.False(t, hasQueuedTrack, "an unknown album must enqueue nothing")

	renderedNotifications := model.notificationModel.Render(80, 24)
	assert.Contains(
		t,
		flattenRender(testutil.StripANSI(renderedNotifications)),
		"the album under the cursor is not in the library w_w",
	)
}

func TestHandlePopTrackAction(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	// popping from an empty queue reports nothing.
	model.handlePopTrackAction()
	assert.False(t, model.notificationModel.HasActiveNotifications())

	seedLibraryTrack(model, "/track.flac")
	model.handlePlaylistEnqueueAction(trackTarget("/track.flac"), false)
	model.handlePopTrackAction()

	_, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	assert.False(t, hasQueuedTrack, "the popped track must leave the queue")

	renderedNotifications := model.notificationModel.Render(80, 24)
	assert.Contains(t, flattenRender(testutil.StripANSI(renderedNotifications)), "popped title of /track.flac")
}

func TestHandlePlayOrPauseActionEmptyQueue(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	command := model.handlePlayOrPauseAction()
	assert.Nil(t, command)

	renderedNotifications := model.notificationModel.Render(80, 24)
	assert.Contains(
		t,
		flattenRender(testutil.StripANSI(renderedNotifications)),
		"the queue is empty, nothing to play w_w",
	)
}

func TestHandlePlayOrPauseActionUsesSelectionOverHead(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	for _, path := range []string{"/a.flac", "/b.flac"} {
		seedLibraryTrack(model, path)
		model.handlePlaylistEnqueueAction(trackTarget(path), false)
	}

	model.playlistModel.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"})

	command := model.handlePlayOrPauseAction()
	require.NotNil(t, command)

	message := executeCmd(t, command)
	result, ok := message.(playbackResultMessage)

	require.True(t, ok, "the play command must surface a playbackResultMessage, got %T", message)
	assert.Equal(t, "/b.flac", result.filePath)
	assert.False(t, result.isNextTrack, "a manual play is not an automatic advance")
}

func TestHandlePlayOrPauseActionWithTerminatedPlayer(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	seedLibraryTrack(model, "/a.flac")
	model.handlePlaylistEnqueueAction(trackTarget("/a.flac"), false)
	model.playlistModel.SetPlayingTrack("/a.flac")

	command := model.handleTrackEndedMessage(trackEndedMessage{trackPath: "/a.flac"})
	assert.Nil(t, command, "a dead player must not spawn a play command")

	renderedNotifications := model.notificationModel.Render(80, 24)
	assert.Contains(t, flattenRender(testutil.StripANSI(renderedNotifications)), "playback is unavailable x_x")
}

func TestHandlePopTrackActionRemovesThePlayingTrack(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	for _, path := range []string{"/a.flac", "/b.flac"} {
		seedLibraryTrack(model, path)
		model.handlePlaylistEnqueueAction(trackTarget(path), false)
	}
	model.playlistModel.SetPlayingTrack("/a.flac")

	// the cursor sits on the head, the played track.
	model.handlePopTrackAction()

	_, hasTrack := model.playlistModel.AdvancePlayingTrack()
	assert.False(t, hasTrack, "advancing from a popped played track must stop instead of skipping")

	playingPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.False(t, hasPlayingTrack, "popping the playing track must reset the playing track")
	assert.Equal(t, "", playingPath)

	renderedFooter := model.footerModel.Render(80)
	assert.Contains(t, testutil.StripANSI(renderedFooter), "Idle", "popping the playing track must reset the footer")
	assert.NotContains(t, testutil.StripANSI(renderedFooter), "song", "the footer must drop the popped track's title")
}

func TestHandlePopTrackActionKeepsPlayingOtherTrack(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	for _, path := range []string{"/a.flac", "/b.flac"} {
		seedLibraryTrack(model, path)
		model.handlePlaylistEnqueueAction(trackTarget(path), false)
	}
	model.playlistModel.SetPlayingTrack("/b.flac")
	model.footerModel.SetMode(footer.ModePlaying)
	model.footerModel.SetTrackTitle("title of /b.flac")

	model.handlePopTrackAction()

	_, hasTrack := model.playlistModel.FirstTrackPath()
	assert.True(t, hasTrack, "the played track must stay in the queue")

	playingPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.True(t, hasPlayingTrack, "popping another track must not reset the playing track")
	assert.Equal(t, "/b.flac", playingPath)

	renderedFooter := model.footerModel.Render(80)
	assert.Contains(t, testutil.StripANSI(renderedFooter), "Playing", "popping another track must not idle the footer")
	assert.Contains(
		t,
		testutil.StripANSI(renderedFooter),
		"title of /b.flac",
		"the footer must keep the playing track's title",
	)
}

func TestHandleClearPlaylistAction(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	testTonePath := "testdata/test_tone.wav"
	toneFile := &audio.AudioFile{Path: testTonePath, Title: "tone", Artist: "artist", Album: "album"}

	// clearing an empty queue notifies without any command.
	model.handleClearPlaylistAction()
	renderedNotifications := model.notificationModel.Render(80, 24)
	assert.Contains(
		t,
		flattenRender(testutil.StripANSI(renderedNotifications)),
		"the queue is already empty w_w",
	)

	for _, path := range []string{"/a.flac", "/b.flac"} {
		seedLibraryTrack(model, path)
		model.handlePlaylistEnqueueAction(trackTarget(path), false)
	}
	model.library.File[testTonePath] = toneFile
	model.handlePlaylistEnqueueAction(trackTarget(testTonePath), false)
	model.playlistModel.SetPlayingTrack(testTonePath)

	model.handleClearPlaylistAction()

	_, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	assert.False(t, hasQueuedTrack, "a cleared queue must hold no tracks")

	_, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.False(t, hasPlayingTrack, "a cleared queue must reset the playing track")

	renderedFooter := model.footerModel.Render(80)
	assert.Contains(
		t,
		testutil.StripANSI(renderedFooter),
		"Idle",
		"clearing must stop the playing track and idle the footer",
	)
	assert.NotContains(t, testutil.StripANSI(renderedFooter), "song", "clearing must drop the playing track's title")

	// the player must have been stopped, so re-enqueueing and re-playing the cleared track loads fresh.
	model.handlePlaylistEnqueueAction(trackTarget(testTonePath), false)
	command := model.handlePlayOrPauseAction()
	require.NotNil(t, command, "a re-enqueued track after a clear must be playable")

	message := executeCmd(t, command)
	result, ok := message.(playbackResultMessage)
	require.True(t, ok, "the play command must surface a playbackResultMessage, got %T", message)
	assert.NoError(t, result.err)
	assert.False(t, result.isPaused, "a play after clear must start fresh, not toggle pause")

	model.handlePlaybackResultMessage(result)
	renderedFooter = model.footerModel.Render(80)
	assert.Contains(
		t,
		testutil.StripANSI(renderedFooter),
		"Playing",
		"a play after clear must resume playing, not idle",
	)
	assert.Contains(
		t,
		testutil.StripANSI(renderedFooter),
		"tone",
		"a play after clear must carry the re-enqueued track's title",
	)
}

func TestHandlePlayPauseLoadedActionFallsBackToQueueHead(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	seedLibraryTrack(model, "/a.flac")
	model.handlePlaylistEnqueueAction(trackTarget("/a.flac"), false)

	command := model.handlePlayPauseLoadedAction()
	require.NotNil(t, command, "an idle loaded track must start playing")

	message := executeCmd(t, command)
	result, ok := message.(playbackResultMessage)

	require.True(t, ok, "the play command must surface a playbackResultMessage, got %T", message)
	assert.Equal(t, "/a.flac", result.filePath)
	assert.False(t, result.isNextTrack, "a manual play is not an automatic advance")
	assert.False(t, result.isPaused, "playing an idle track must not report a pause")
}

func TestHandlePlayPauseLoadedActionTogglesPauseOfLoadedTrack(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	seedLibraryTrack(model, "/a.flac")
	model.handlePlaylistEnqueueAction(trackTarget("/a.flac"), false)
	model.playlistModel.SetPlayingTrack("/a.flac")

	_, playErr := newLivePlayerForTest(t).Play("/a.flac")
	require.NoError(t, playErr)

	command := model.handlePlayPauseLoadedAction()
	require.NotNil(t, command)

	message := executeCmd(t, command)
	result, ok := message.(playbackResultMessage)

	require.True(t, ok, "the toggle command must surface a playbackResultMessage, got %T", message)
	assert.Equal(t, "/a.flac", result.filePath)
}

func TestHandlePlayPauseLoadedActionEmptyQueue(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	command := model.handlePlayPauseLoadedAction()
	assert.Nil(t, command)

	renderedNotifications := model.notificationModel.Render(80, 24)
	assert.Contains(
		t,
		flattenRender(testutil.StripANSI(renderedNotifications)),
		"the queue is empty, nothing to play w_w",
	)
}

func TestHandleTrackEndedAfterClearRecoversFooter(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	seedLibraryTrack(model, "/a.flac")
	model.handlePlaylistEnqueueAction(trackTarget("/a.flac"), false)
	model.playlistModel.SetPlayingTrack("/a.flac")
	model.footerModel.SetMode(footer.ModePlaying)
	model.footerModel.SetTrackTitle("title of /a.flac")

	model.playlistModel.Clear()

	model.handleTrackEndedMessage(trackEndedMessage{trackPath: "/a.flac"})

	assert.Contains(t, testutil.StripANSI(model.footerModel.Render(80)), "Idle")
	_, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.False(t, hasPlayingTrack)
}

func TestHandlePlaybackResultMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                 string
		message              playbackResultMessage
		wantFooterText       string
		wantFooterTitle      string
		wantNotification     bool
		wantNotificationText string
	}{
		{
			name:             "busy errors are swallowed",
			message:          playbackResultMessage{err: fmt.Errorf("[audio:Play] %w", audio.ErrBusy)},
			wantFooterText:   "Idle",
			wantNotification: false,
		},
		{
			name:                 "play errors idle the footer and notify",
			message:              playbackResultMessage{err: errors.New("decoder exploded")},
			wantFooterText:       "Idle",
			wantNotification:     true,
			wantNotificationText: "playback did not respond x_x: decoder exploded",
		},
		{
			name:                 "manual play plays the footer and notifies",
			message:              playbackResultMessage{trackTitle: "song", filePath: "/a.flac"},
			wantFooterText:       "Playing",
			wantFooterTitle:      "song",
			wantNotification:     true,
			wantNotificationText: "playing song",
		},
		{
			name:             "automatic advance plays the footer without notifying",
			message:          playbackResultMessage{trackTitle: "song", filePath: "/a.flac", isNextTrack: true},
			wantFooterText:   "Playing",
			wantFooterTitle:  "song",
			wantNotification: false,
		},
		{
			name:                 "pause marks the footer paused and notifies",
			message:              playbackResultMessage{trackTitle: "song", filePath: "/a.flac", isPaused: true},
			wantFooterText:       "Paused",
			wantNotification:     true,
			wantNotificationText: "paused song",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.handlePlaybackResultMessage(test.message)

			assert.Contains(
				t,
				testutil.StripANSI(model.footerModel.Render(80)),
				test.wantFooterText,
				"footer mode text mismatch",
			)
			assert.Contains(
				t,
				testutil.StripANSI(model.footerModel.Render(80)),
				test.wantFooterTitle,
				"footer title mismatch",
			)
			assert.Equal(t, test.wantNotification, model.notificationModel.HasActiveNotifications())

			if test.wantNotification {
				renderedNotifications := model.notificationModel.Render(80, 24)
				assert.Contains(t, flattenRender(testutil.StripANSI(renderedNotifications)), test.wantNotificationText)
			}
		})
	}
}

func TestHandlePlaybackResultMessageRecordsPlayedTrackOnlyForManualPlays(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	model.handlePlaybackResultMessage(playbackResultMessage{filePath: "/manual.flac"})
	path, hasPlayed := model.playlistModel.PlayingTrackPath()

	require.True(t, hasPlayed)
	assert.Equal(t, "/manual.flac", path)

	model.handlePlaybackResultMessage(playbackResultMessage{filePath: "/auto.flac", isNextTrack: true})

	path, _ = model.playlistModel.PlayingTrackPath()
	assert.Equal(t, "/manual.flac", path, "an automatic advance must not re-record the played track")
}

func TestAnnounceNowPlayingCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		authenticated bool
		seedTrack     bool
		tagArtist     string
		tagTitle      string
		wantCommand   bool
	}{
		{
			name:          "an authenticated play of a tagged track announces",
			authenticated: true,
			seedTrack:     true,
			tagArtist:     "artist",
			tagTitle:      "title of /a.flac",
			wantCommand:   true,
		},
		{
			name:          "an unauthenticated play stays silent",
			authenticated: false,
			seedTrack:     true,
			tagArtist:     "artist",
			tagTitle:      "title of /a.flac",
			wantCommand:   false,
		},
		{
			name:          "a track missing an artist is skipped",
			authenticated: true,
			seedTrack:     true,
			tagArtist:     "",
			tagTitle:      "title of /a.flac",
			wantCommand:   false,
		},
		{
			name:          "a track missing a title is skipped",
			authenticated: true,
			seedTrack:     true,
			tagArtist:     "artist",
			tagTitle:      "",
			wantCommand:   false,
		},
		{
			name:          "an unknown track path is skipped",
			authenticated: true,
			seedTrack:     false,
			wantCommand:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			if test.authenticated {
				model.scrobbleClient.SetSession("session123", "listener")
			}

			if test.seedTrack {
				model.library.File["/a.flac"] = &audio.AudioFile{
					Path:   "/a.flac",
					Artist: test.tagArtist,
					Title:  test.tagTitle,
				}
			}

			command := model.announceNowPlaying("/a.flac")
			if test.wantCommand {
				assert.NotNil(t, command, "an authenticated tagged play must announce now playing")
			} else {
				assert.Nil(t, command, "the play must not announce now playing")
			}
		})
	}
}

func TestHandlePlaybackResultMessageAnnouncesNowPlayingOnlyWhenPlaying(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.scrobbleClient.SetSession("session123", "listener")
	seedLibraryTrack(model, "/a.flac")

	command := model.handlePlaybackResultMessage(playbackResultMessage{trackTitle: "song", filePath: "/a.flac"})
	assert.NotNil(t, command, "a confirmed play must announce now playing")

	pausedCommand := model.handlePlaybackResultMessage(
		playbackResultMessage{trackTitle: "song", filePath: "/a.flac", isPaused: true},
	)
	assert.Nil(t, pausedCommand, "a pause must not announce now playing")
}

func TestHandleNowPlayingResultMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		err              error
		wantNotification bool
	}{
		{
			name:             "an invalid session key surfaces",
			err:              scrobble.ErrInvalidSessionKey,
			wantNotification: true,
		},
		{
			name:             "an ordinary failure is dropped",
			err:              errors.New("service unavailable"),
			wantNotification: false,
		},
		{
			name:             "a successful announcement is silent",
			err:              nil,
			wantNotification: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.handleNowPlayingResultMessage(nowPlayingResultMessage{err: test.err})

			assert.Equal(t, test.wantNotification, model.notificationModel.HasActiveNotifications())
			if test.wantNotification {
				flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
				assert.Contains(t, flattened, "last.fm rejected the session key")
			}
		})
	}
}

func TestHandleScrobbleResultMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		err              error
		wantNotification bool
	}{
		{
			name:             "an invalid session key surfaces",
			err:              scrobble.ErrInvalidSessionKey,
			wantNotification: true,
		},
		{
			name:             "an ordinary failure is dropped",
			err:              errors.New("service unavailable"),
			wantNotification: false,
		},
		{
			name:             "a successful scrobble is silent",
			err:              nil,
			wantNotification: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.handleScrobbleResultMessage(scrobbleResultMessage{err: test.err})

			assert.Equal(t, test.wantNotification, model.notificationModel.HasActiveNotifications())
			if test.wantNotification {
				flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
				assert.Contains(t, flattened, "last.fm rejected the session key")
			}
		})
	}
}

func TestScrobbleTrackForResolvesLibraryTrack(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.library.File["/a.flac"] = &audio.AudioFile{
		Path:   "/a.flac",
		Artist: "fishmans",
		Title:  "long season",
		Album:  "98.12.28",
		Track:  "3",
		Length: 215,
	}

	track := model.scrobbleTrackFor("/a.flac")

	assert.Equal(t, "fishmans", track.Artist)
	assert.Equal(t, "long season", track.Title)
	assert.Equal(t, "98.12.28", track.Album)
	assert.Equal(t, "3", track.TrackNumber)
	assert.Equal(t, 215, track.Duration)
	assert.True(t, track.Timestamp.IsZero(), "the resolved payload carries no timestamp, the tracker stamps it")
}

func TestScrobbleTrackForRejectsUnknownOrUntagged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		seed   bool
		artist string
		title  string
	}{
		{name: "an unknown path", seed: false},
		{name: "a track without an artist", seed: true, title: "title"},
		{name: "a track without a title", seed: true, artist: "artist"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			if test.seed {
				model.library.File["/a.flac"] = &audio.AudioFile{
					Path:   "/a.flac",
					Artist: test.artist,
					Title:  test.title,
				}
			}

			assert.Equal(t, scrobble.ScrobbleTrack{}, model.scrobbleTrackFor("/a.flac"))
		})
	}
}

func TestScrobbleCommandForGatesOnShouldScrobble(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	assert.Nil(t, model.scrobbleCommandFor(scrobble.ScrobbleTrack{Artist: "a", Title: "t"}, false))
	assert.NotNil(t, model.scrobbleCommandFor(scrobble.ScrobbleTrack{Artist: "a", Title: "t"}, true))
}

func TestHandlePlaybackResultMessageArmsTracker(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.scrobbleClient.SetSession("session123", "listener")
	model.library.File["/a.flac"] = &audio.AudioFile{
		Path: "/a.flac", Artist: "artist", Title: "title", Length: 200,
	}

	model.handlePlaybackResultMessage(playbackResultMessage{filePath: "/a.flac", trackTitle: "title"})

	track, shouldScrobble := model.scrobbleTracker.Stop(100 * time.Second)
	assert.True(t, shouldScrobble, "a confirmed play must arm the tracker")
	assert.Equal(t, "artist", track.Artist)
}

func TestHandlePlaybackResultMessageScrobblesDisplacedTrack(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.scrobbleClient.SetSession("session123", "listener")
	model.library.File["/old.flac"] = &audio.AudioFile{Path: "/old.flac", Artist: "artist", Title: "old", Length: 200}
	model.library.File["/new.flac"] = &audio.AudioFile{Path: "/new.flac", Artist: "artist", Title: "new", Length: 200}

	model.scrobbleTracker.Start("/old.flac", model.scrobbleTrackFor("/old.flac"), 0, time.Now())
	model.config.Metatag.MusicBrainzAutoLookup = false

	// a fresh load of a different path displaces the timed track and scrobbles it on the displaced seconds.
	command := model.handlePlaybackResultMessage(playbackResultMessage{
		filePath:               "/new.flac",
		trackTitle:             "new",
		displacedPlayedSeconds: 150,
	})

	batch, isBatch := executeCmd(t, command).(tea.BatchMsg)
	require.True(
		t,
		isBatch,
		"an authenticated displaced play must return the now-playing, scrobble, and progress-tick commands",
	)
	assert.Len(
		t,
		batch,
		3,
		"the displaced track crossed the threshold and must add its scrobble command alongside the progress tick",
	)

	_, shouldScrobbleNewTrack := model.scrobbleTracker.Stop(0)
	assert.False(t, shouldScrobbleNewTrack, "the new track is the timed one now, not yet scrobbled")
}

func TestStopPlaybackAndScrobbleReturnsCommandAndResets(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.scrobbleClient.SetSession("session123", "listener")
	model.library.File["/a.flac"] = &audio.AudioFile{
		Path: "/a.flac", Artist: "artist", Title: "title", Length: 200,
	}
	model.scrobbleTracker.Start("/a.flac", model.scrobbleTrackFor("/a.flac"), 0, time.Now())
	model.playlistModel.SetPlayingTrack("/a.flac")
	model.footerModel.SetMode(footer.ModePlaying)

	command := model.stopPlaybackAndScrobble("/a.flac")

	assert.Nil(t, command, "a dead test player reports no listened time, so nothing scrobbles")

	playingPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.False(t, hasPlayingTrack, "stopping must clear the playing track")
	assert.Empty(t, playingPath)
}

func TestHandleTrackEndedMessageScrobblesFinishedTrack(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)
	model.scrobbleClient.SetSession("session123", "listener")

	seedLibraryTrack(model, "/a.flac")
	model.library.File["/a.flac"].Length = 200
	model.handlePlaylistEnqueueAction(trackTarget("/a.flac"), false)
	model.playlistModel.SetPlayingTrack("/a.flac")
	model.scrobbleTracker.Start("/a.flac", model.scrobbleTrackFor("/a.flac"), 0, time.Now())

	command := model.handleTrackEndedMessage(trackEndedMessage{trackPath: "/a.flac"})

	require.NotNil(t, command, "a finished track must produce a command")

	_, shouldScrobble := model.scrobbleTracker.End()
	assert.False(t, shouldScrobble, "the finished track's timer must clear")
}

func TestHandleTrackEndedMessage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		playMode       string
		repeatMode     string
		message        trackEndedMessage
		wantCommand    bool
		wantFooterIdle bool
	}{
		{
			name:           "a stale path is dropped",
			playMode:       "sequential",
			repeatMode:     "all",
			message:        trackEndedMessage{trackPath: "/stale.flac"},
			wantFooterIdle: false,
		},
		{
			name:           "advancing past the tail idles the footer",
			playMode:       "sequential",
			repeatMode:     "off",
			message:        trackEndedMessage{trackPath: "/a.flac"},
			wantFooterIdle: true,
		},
		{
			name:        "advance chains the next play command and does not notify",
			playMode:    "sequential",
			repeatMode:  "all",
			message:     trackEndedMessage{trackPath: "/a.flac"},
			wantCommand: true,
		},
		{
			name:        "single mode with repeat replays the same track",
			playMode:    "single",
			repeatMode:  "all",
			message:     trackEndedMessage{trackPath: "/a.flac"},
			wantCommand: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestUI(t)
			model.player = newLivePlayerForTest(t)

			for _, path := range []string{"/a.flac", "/b.flac"} {
				seedLibraryTrack(model, path)
				model.handlePlaylistEnqueueAction(trackTarget(path), false)
			}

			model.playlistModel.SetPlayingTrack("/a.flac")
			applyModesToPlaylist(t, model.playlistModel, test.playMode, test.repeatMode)

			command := model.handleTrackEndedMessage(test.message)

			if !test.wantCommand {
				assert.Nil(t, command)
			} else {
				require.NotNil(t, command)

				message := unwrapBatchMsg(executeCmd(t, command))
				result, ok := message.(playbackResultMessage)

				require.True(t, ok, "the advance command must surface a playbackResultMessage, got %T", message)
				assert.True(t, result.isNextTrack, "an automatic advance must tag its result")
			}

			if test.wantFooterIdle {
				assert.Contains(t, testutil.StripANSI(model.footerModel.Render(80)), "Idle")
				assert.NotContains(t, testutil.StripANSI(model.footerModel.Render(80)), "song")
			}
		})
	}
}

func TestHandleTrackEndedMessageQueueWithoutRepeatDoesNotAdvance(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	seedLibraryTrack(model, "/a.flac")
	model.handlePlaylistEnqueueAction(trackTarget("/a.flac"), false)
	model.playlistModel.SetPlayingTrack("/a.flac")
	model.playlistModel.CycleRepeatMode()
	require.Contains(t, testutil.StripANSI(model.playlistModel.Render(80, 24)), "no repeat")
	command := model.handleTrackEndedMessage(trackEndedMessage{trackPath: "/a.flac"})
	assert.Nil(t, command)
	assert.Contains(t, testutil.StripANSI(model.footerModel.Render(80)), "Idle")
	assert.NotContains(
		t,
		testutil.StripANSI(model.playlistModel.Render(80, 24)),
		"▶",
		"the queue highlight must drop with the idle transition",
	)
}

func TestAdvanceToPlayableTrackSkipsUnsupportedFormats(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.playlistModel.PushBatch([]audio.AudioFile{
		{Path: "/music/playing.flac", Title: "playing"},
		{Path: "/music/unsupported.m4a", Title: "unsupported"},
		{Path: "/music/playable.wav", Title: "playable"},
	})
	model.playlistModel.SetPlayingTrack("/music/playing.flac")

	nextTrack, hasTrack := model.advanceToPlayableTrack()

	require.True(t, hasTrack, "a supported track behind the unsupported one must be returned")
	assert.Equal(t, "/music/playable.wav", nextTrack.Path)

	playingPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.True(t, hasPlayingTrack, "the played track must land on the returned one")
	assert.Equal(t, "/music/playable.wav", playingPath)

	renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, renderedNotifications, "skipping unsupported, unsupported format")
}

func TestAdvanceToPlayableTrackReturnsSupportedNeighbourWithoutSkipping(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.playlistModel.PushBatch([]audio.AudioFile{
		{Path: "/music/a.flac"},
		{Path: "/music/b.mp3"},
	})
	model.playlistModel.SetPlayingTrack("/music/a.flac")

	nextTrack, hasTrack := model.advanceToPlayableTrack()

	require.True(t, hasTrack)
	assert.Equal(t, "/music/b.mp3", nextTrack.Path)
	assert.False(
		t,
		model.notificationModel.HasActiveNotifications(),
		"a supported neighbour must be played without notifying",
	)
}

func TestAdvanceToPlayableTrackExhaustsQueueWithoutPlayableTrack(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.playlistModel.PushBatch([]audio.AudioFile{
		{Path: "/music/a.m4a", Title: "a"},
		{Path: "/music/b.aac", Title: "b"},
	})
	model.playlistModel.SetPlayingTrack("/music/a.m4a")

	nextTrack, hasTrack := model.advanceToPlayableTrack()

	assert.False(t, hasTrack, "a queue without decoders must exhaust instead of looping forever")
	assert.Equal(t, audio.AudioFile{}, nextTrack)

	// the probe is bounded by the queue length, so each position is skipped exactly once.
	renderedNotifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Equal(
		t,
		model.playlistModel.QueueLength(),
		strings.Count(renderedNotifications, "unsupported format"),
		"the skip probe must be bounded by the queue length",
	)
}

func TestAdvanceToPlayableTrackEmptyQueue(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	_, hasTrack := model.advanceToPlayableTrack()

	assert.False(t, hasTrack, "an empty queue must not advance")
	assert.False(t, model.notificationModel.HasActiveNotifications(), "an empty queue must not notify")
}

func TestTrackEndedMessageRoundsTripThroughUpdate(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	for _, path := range []string{"/a.flac", "/b.flac"} {
		seedLibraryTrack(model, path)
		model.handlePlaylistEnqueueAction(trackTarget(path), false)
	}
	model.playlistModel.SetPlayingTrack("/a.flac")

	updatedModel, command := model.Update(trackEndedMessage{trackPath: "/a.flac"})
	require.NotNil(t, command, "a live advance must return a command")

	_, ok := updatedModel.(*UIModel)
	require.True(t, ok, "Update returned %T, want *UIModel", updatedModel)

	message := unwrapBatchMsg(executeCmd(t, command))
	result, ok := message.(playbackResultMessage)

	require.True(t, ok, "the advance command must surface a playbackResultMessage, got %T", message)
	assert.Equal(t, "/b.flac", result.filePath)
	assert.True(t, result.isNextTrack)
}

func applyModesToPlaylist(t *testing.T, playlistModel *playlist.Model, playMode string, repeatMode string) {
	t.Helper()

	pressMode := map[string]int{"sequential": 0, "shuffle": 1, "single": 2}
	pressRepeat := map[string]int{"all": 0, "off": 1}
	repeatLabels := map[string]string{"all": "repeat", "off": "no repeat"}

	for range pressMode[playMode] {
		playlistModel.HandleMessage(tea.KeyPressMsg{Code: tea.KeyTab})
	}

	for range pressRepeat[repeatMode] {
		playlistModel.CycleRepeatMode()
	}

	require.Contains(t, renderPlaylistCard(t, playlistModel), playMode, "play mode label mismatch after cycling")
	require.Contains(
		t,
		renderPlaylistCard(t, playlistModel),
		repeatLabels[repeatMode],
		"repeat mode label mismatch after cycling",
	)
}

func renderPlaylistCard(t *testing.T, playlistModel *playlist.Model) string {
	t.Helper()
	return testutil.StripANSI(playlistModel.Render(80, 24))
}

func TestWhichkeyBindingsForPlaylistState(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	bindings := model.commandBindingsFor(uiPlaylist)

	var popTrackBound bool
	var reloadConfigBound bool
	var repeatModeBound bool
	var playModeBound bool
	var clearPlaylistBound bool
	var toggleMuteBound bool
	for _, binding := range bindings {
		if _, isPopTrack := binding.Action.(action.PopTrackAction); isPopTrack {
			popTrackBound = true
		}

		if _, isReloadConfig := binding.Action.(action.ReloadConfigAction); isReloadConfig {
			reloadConfigBound = true
		}

		if _, isRepeatMode := binding.Action.(action.ToggleRepeatModeAction); isRepeatMode {
			repeatModeBound = true
		}

		if _, isPlayMode := binding.Action.(action.TogglePlayModeAction); isPlayMode {
			playModeBound = true
		}

		if _, isClearPlaylist := binding.Action.(action.ClearPlaylistAction); isClearPlaylist {
			clearPlaylistBound = true
		}

		if _, isToggleMute := binding.Action.(action.ToggleVolumeMuteAction); isToggleMute {
			toggleMuteBound = true
		}
	}

	assert.True(t, popTrackBound, "the playlist state must bind pop_track")
	assert.True(t, reloadConfigBound, "the playlist state must bind reload_config")
	assert.True(t, repeatModeBound, "the playlist state must bind repeat_mode")
	assert.True(t, playModeBound, "the playlist state must bind play_mode")
	assert.True(t, clearPlaylistBound, "the playlist state must bind clear_playlist")
	assert.True(t, toggleMuteBound, "the playlist state must bind toggle_mute")
}

func unwrapBatchMsg(message tea.Msg) tea.Msg {
	for {
		batch, isBatch := message.(tea.BatchMsg)
		if !isBatch {
			return message
		}

		batchCommands := []tea.Cmd(batch)
		if len(batchCommands) == 0 {
			return nil
		}

		message = batchCommands[0]()
	}
}

func flattenRender(rendered string) string {
	stripped := testutil.StripANSI(rendered)
	borders := strings.NewReplacer("╭", "", "─", "", "╮", "", "│", "", "╰", "", "╯", "", "┤", "", "├", "")
	return strings.Join(strings.Fields(borders.Replace(stripped)), " ")
}

func TestHandleEnqueueArtistAction(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	// two albums of one artist, each two tracks.
	for _, path := range []string{
		"/music/artist a/album x/01.flac",
		"/music/artist a/album x/02.flac",
		"/music/artist a/album y/01.flac",
		"/music/artist a/album y/02.flac",
	} {
		model.library.File[path] = &audio.AudioFile{
			Path:   path,
			Artist: "artist a",
			Album:  strings.TrimPrefix(path, "/music/artist a/"),
		}
	}
	catalog := audio.BuildCatalog(model.library)
	model.libraryModel.SetCatalog(catalog)

	require.Len(t, catalog.Artists, 1)
	artistKey := catalog.Artists[0].Key

	model.handlePlaylistEnqueueAction(artistTarget(artistKey), false)

	_, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	require.True(t, hasQueuedTrack, "a library artist must enqueue")
	assert.Equal(t, 4, model.playlistModel.Clear(), "the artist's whole catalog must be queued")
}

func TestHandleEnqueueUnknownArtistAction(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	model.handlePlaylistEnqueueAction(artistTarget("gone artist"), false)

	_, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	assert.False(t, hasQueuedTrack, "an unknown artist must enqueue nothing")

	flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, flattened, "the artist under the cursor is not in the library w_w")
}

func TestHandleEnqueueArtistWithoutTracksReportsEmpty(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	catalog := &audio.Catalog{Artists: []*audio.ArtistEntry{{Key: "artist a", Name: "artist a"}}}
	model.libraryModel.SetCatalog(catalog)

	model.handlePlaylistEnqueueAction(artistTarget("artist a"), false)

	_, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	assert.False(t, hasQueuedTrack)

	flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, flattened, "artist a has no tracks to queue")
}

func TestHandleEnqueueActionClearsBefore(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	model.playlistModel.Push(audio.AudioFile{Path: "/stale.flac", Title: "stale", Artist: "artist a"})
	seedLibraryTrackWithTags(model, "/music/album/01.flac", "artist a", "album x")
	seedLibraryTrackWithTags(model, "/music/album/02.flac", "artist a", "album x")

	catalog := audio.BuildCatalog(model.library)
	model.libraryModel.SetCatalog(catalog)

	albumKey := catalog.Albums[0].Key

	queuedBefore, hasQueuedBefore := model.playlistModel.FirstTrackPath()
	require.True(t, hasQueuedBefore)
	require.Equal(t, "/stale.flac", queuedBefore)

	model.handlePlaylistEnqueueAction(albumTarget(albumKey), true)

	queuedPath, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	require.True(t, hasQueuedTrack, "the clear must be followed by the enqueue")
	assert.Equal(t, "/music/album/01.flac", queuedPath)

	flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, flattened, "cleared 1 track and queued 2 tracks from album x", "notifications: %s", flattened)
}

func TestHandleEnqueueActionClearsLoadedTrackBeforeAutoplay(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	testTonePath := "testdata/test_tone.wav"
	seedLibraryTrackWithTags(model, testTonePath, "artist a", "album x")

	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))
	albumKey := model.libraryModel.Catalog().Albums[0].Key

	// the player really holds the track, so the clear must stop it synchronously before the autoplay decodes a new one.
	_, playErr := model.player.Play(testTonePath)
	require.NoError(t, playErr)
	model.playlistModel.Push(audio.AudioFile{Path: testTonePath})
	model.playlistModel.SetPlayingTrack(testTonePath)
	model.footerModel.SetMode(footer.ModePlaying)

	command := model.handlePlaylistEnqueueAction(albumTarget(albumKey), true)
	require.NotNil(t, command, "an enqueue into the cleared queue must autoplay")

	// the stop runs inside the handler, so the footer is already idle before the autoplay command resolves.
	assert.Contains(
		t,
		testutil.StripANSI(model.footerModel.Render(80)),
		"Idle",
		"clearing a playing track must stop the player synchronously",
	)

	message := unwrapBatchMsg(executeCmd(t, command))
	result, ok := message.(playbackResultMessage)

	require.True(t, ok, "the autoplay must surface a playbackResultMessage, got %T", message)
	assert.Equal(t, testTonePath, result.filePath)
	assert.False(t, result.isPaused, "the stopped track must be loaded fresh, not toggled")
	model.handlePlaybackResultMessage(result)
	assert.Contains(t, testutil.StripANSI(model.footerModel.Render(80)), "Playing")

	// the autoplay left the track playing, so pause it to cover the clear of a paused held track.
	_, pauseErr := model.player.Play(testTonePath)
	require.NoError(t, pauseErr)

	model.playlistModel.Push(audio.AudioFile{Path: testTonePath})
	model.playlistModel.SetPlayingTrack(testTonePath)
	model.footerModel.SetMode(footer.ModePaused)

	command = model.handlePlaylistEnqueueAction(albumTarget(albumKey), true)
	require.NotNil(t, command, "an enqueue into the cleared queue must autoplay")

	// a paused track is held too, so the clear must stop it synchronously as well.
	assert.Contains(
		t,
		testutil.StripANSI(model.footerModel.Render(80)),
		"Idle",
		"clearing a paused track must stop the player synchronously",
	)

	message = unwrapBatchMsg(executeCmd(t, command))
	result, ok = message.(playbackResultMessage)

	require.True(t, ok, "the autoplay must surface a playbackResultMessage, got %T", message)
	assert.Equal(t, testTonePath, result.filePath)
	assert.False(t, result.isPaused, "the stopped track must be loaded fresh, not resumed")
}

func TestHandleEnqueueActionFailedTargetKeepsQueue(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	seedLibraryTrack(model, "/stale.flac")
	model.playlistModel.Push(audio.AudioFile{Path: "/stale.flac"})

	model.handlePlaylistEnqueueAction(artistTarget("gone artist"), true)

	_, hasQueuedTrack := model.playlistModel.FirstTrackPath()
	assert.True(t, hasQueuedTrack, "a failed enqueue must leave the queue untouched")
}

func TestHandleEnqueueActionWithoutClearQueuesDuplicatesRejected(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	seedLibraryTrackWithTags(model, "/music/album/01.flac", "artist a", "album x")
	seedLibraryTrackWithTags(model, "/music/album/02.flac", "artist a", "album x")

	catalog := audio.BuildCatalog(model.library)
	model.libraryModel.SetCatalog(catalog)
	albumKey := catalog.Albums[0].Key

	model.playlistModel.Push(audio.AudioFile{Path: "/music/album/01.flac"})
	model.handlePlaylistEnqueueAction(albumTarget(albumKey), false)
	assert.Equal(t, 2, model.playlistModel.Clear(), "the pre-queued duplicate stays, the newly queued track joins it")

	flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(
		t,
		flattened,
		"queued 1 track from album x, 1 track already in the queue",
		"notifications: %s",
		flattened,
	)
}

// trackTarget, albumTarget, and artistTarget build the enqueue targets the handler tests resolve with.
func trackTarget(filePath string) library.EnqueueTarget {
	return library.EnqueueTarget{Kind: library.EnqueueTrack, Value: filePath}
}

func albumTarget(albumKey string) library.EnqueueTarget {
	return library.EnqueueTarget{Kind: library.EnqueueAlbum, Value: albumKey}
}

func artistTarget(artistKey string) library.EnqueueTarget {
	return library.EnqueueTarget{Kind: library.EnqueueArtist, Value: artistKey}
}

// seedLibraryTrackWithTags seeds a library track carrying explicit artist and album tags.
func seedLibraryTrackWithTags(model *UIModel, path string, artist string, album string) {
	model.library.File[path] = &audio.AudioFile{
		Path:   path,
		Title:  "title of " + path,
		Artist: artist,
		Album:  album,
	}
}

func TestHandleEnqueueActionAutoplaysFirstAcceptedWhenIdle(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	// two tracks of one album. the first accepted track is the album's first track.
	seedLibraryTrackWithTags(model, "/music/album/01.flac", "artist a", "album x")
	seedLibraryTrackWithTags(model, "/music/album/02.flac", "artist a", "album x")

	catalog := audio.BuildCatalog(model.library)
	model.libraryModel.SetCatalog(catalog)

	command := model.handlePlaylistEnqueueAction(albumTarget(catalog.Albums[0].Key), false)
	require.NotNil(t, command, "an enqueue into an idle player must autoplay its first accepted track")

	message := unwrapBatchMsg(executeCmd(t, command))
	result, ok := message.(playbackResultMessage)

	require.True(t, ok, "the autoplay must surface a playbackResultMessage, got %T", message)
	assert.Equal(t, "/music/album/01.flac", result.filePath)
	assert.False(t, result.isNextTrack, "an enqueue autoplay is a user-track play, not an advance")
}

func TestHandleEnqueueActionAutoplaysFirstNewlyAcceptedNotQueueHead(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	seedLibraryTrackWithTags(model, "/old.flac", "artist a", "album old")
	seedLibraryTrackWithTags(model, "/new.flac", "artist a", "album x")

	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))
	albumKey := model.libraryModel.Catalog().Albums[0].Key

	model.playlistModel.Push(audio.AudioFile{Path: "/old.flac"})

	for _, albumEntry := range model.libraryModel.Catalog().Albums {
		if albumEntry.Name == "album x" {
			albumKey = albumEntry.Key
		}
	}

	command := model.handlePlaylistEnqueueAction(albumTarget(albumKey), false)
	require.NotNil(t, command, "the first newly accepted track must autoplay")

	message := unwrapBatchMsg(executeCmd(t, command))
	result, ok := message.(playbackResultMessage)
	require.True(t, ok)
	assert.Equal(t, "/new.flac", result.filePath)
}

func TestHandleEnqueueActionWithPlayingTrackDoesNotAutoplay(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)

	seedLibraryTrackWithTags(model, "/a.flac", "artist a", "album x")
	seedLibraryTrackWithTags(model, "/b.flac", "artist a", "album x")

	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))
	albumKey := model.libraryModel.Catalog().Albums[0].Key

	seedLibraryTrackWithTags(model, "/playing.flac", "artist a", "album other")

	model.playlistModel.Push(audio.AudioFile{Path: "/playing.flac"})
	model.playlistModel.SetPlayingTrack("/playing.flac")

	command := model.handlePlaylistEnqueueAction(albumTarget(albumKey), false)

	assert.Nil(t, command, "an enqueue while a track plays must not autoplay")
	playingPath, _ := model.playlistModel.PlayingTrackPath()
	assert.Equal(t, "/playing.flac", playingPath)
}

func TestHandleEnqueueActionDeadPlayerWarnsAndNoCommand(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	seedLibraryTrack(model, "/a.flac")
	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))

	command := model.handlePlaylistEnqueueAction(trackTarget("/a.flac"), false)

	assert.Nil(t, command)
	assert.Equal(t, 1, model.playlistModel.Clear(), "the enqueue itself must still land")

	flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(
		t,
		flattened,
		"playback is unavailable x_x",
		"the failed autoplay attempt must warn, notifications: %s",
		flattened,
	)
}

func TestHandlePlaybackResultMessageStartsProposalLookupOnNewPlay(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	trackPath := "/music/song.flac"

	model.handlePlaybackResultMessage(playbackResultMessage{trackTitle: "song", filePath: trackPath})
	firstGeneration := model.musicBrainzProposalGeneration
	assert.Positive(t, firstGeneration, "a new play must start a proposal lookup when enabled")

	// resuming the same paused track keeps the existing lookup instead of starting a new one.
	model.handlePlaybackResultMessage(playbackResultMessage{trackTitle: "song", filePath: trackPath, isResume: true})
	assert.Equal(t, firstGeneration, model.musicBrainzProposalGeneration)

	model.config.Metatag.MusicBrainzAutoLookup = false
	model.handlePlaybackResultMessage(playbackResultMessage{trackTitle: "other", filePath: "/music/other.flac"})
	assert.Equal(t, firstGeneration+1, model.musicBrainzProposalGeneration)
}

func TestHandleMusicBrainzProposalMessages(t *testing.T) {
	t.Parallel()

	trackPath := "/music/song.flac"

	t.Run("changes store a proposal and notify", func(t *testing.T) {
		t.Parallel()

		model := newTestUI(t)
		seedLibraryTrack(model, trackPath)
		model.library.File[trackPath].Title = "Old Title"
		model.playlistModel.SetPlayingTrack(trackPath)
		model.musicBrainzProposalGeneration = 7

		cancelCalls := 0
		command := model.handleMusicBrainzProposalStartMessage(musicBrainzProposalStartMessage{
			generation:   7,
			trackPath:    trackPath,
			result:       make(chan musicBrainzProposalResultMessage, 1),
			lookupCancel: func() { cancelCalls++ },
		})
		require.NotNil(t, command)
		require.NotNil(t, model.musicBrainzProposalCancel)

		model.handleMusicBrainzProposalResultMessage(musicBrainzProposalResultMessage{
			generation: 7,
			trackPath:  trackPath,
			metatags:   musicBrainzTestMetatags(),
			metadata:   musicBrainzTestMetadata(),
		})

		assert.Equal(t, 1, cancelCalls)
		assert.Nil(t, model.musicBrainzProposalCancel)
		require.NotNil(t, model.pendingMusicBrainzProposal)
		assert.Equal(t, trackPath, model.pendingMusicBrainzProposal.TrackPath)
		notifications := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
		assert.Contains(t, notifications, "MusicBrainz proposes changes")
		assert.Contains(t, notifications, "Old Title")
		assert.Contains(t, notifications, "f9")
	})

	t.Run("no changes stay silent", func(t *testing.T) {
		t.Parallel()

		model := newTestUI(t)
		seedLibraryTrack(model, trackPath)
		model.playlistModel.SetPlayingTrack(trackPath)
		model.musicBrainzProposalGeneration = 2

		model.handleMusicBrainzProposalResultMessage(musicBrainzProposalResultMessage{
			generation: 2,
			trackPath:  trackPath,
			metatags:   musicBrainzTestMetatags(),
			metadata: musicbrainzapi.TrackMetadata{
				Title:  "Old Title",
				Album:  "Old Album",
				Artist: "Aphex Twin",
			},
		})

		assert.Nil(t, model.pendingMusicBrainzProposal)
		assert.False(t, model.notificationModel.HasActiveNotifications())
	})

	t.Run("errors log without notifying", func(t *testing.T) {
		t.Parallel()

		model := newTestUI(t)
		seedLibraryTrack(model, trackPath)
		model.playlistModel.SetPlayingTrack(trackPath)
		model.musicBrainzProposalGeneration = 3

		model.handleMusicBrainzProposalResultMessage(musicBrainzProposalResultMessage{
			generation: 3,
			trackPath:  trackPath,
			err:        errors.New("boom"),
		})

		assert.Nil(t, model.pendingMusicBrainzProposal)
		assert.False(t, model.notificationModel.HasActiveNotifications())
		entries := model.logger.Logs()
		require.Len(t, entries, 1)
		assert.Equal(t, logging.LevelWarning, entries[0].Level)
		assert.Contains(t, entries[0].Message, trackPath)
		assert.Contains(t, entries[0].Message, "boom")
	})

	t.Run("canceled errors and stale results stay silent", func(t *testing.T) {
		t.Parallel()

		for _, message := range []musicBrainzProposalResultMessage{
			{generation: 3, trackPath: trackPath, err: context.Canceled},
			{generation: 3, trackPath: "/music/other.flac", metatags: musicBrainzTestMetatags(), metadata: musicBrainzTestMetadata()},
		} {
			model := newTestUI(t)
			seedLibraryTrack(model, trackPath)
			model.playlistModel.SetPlayingTrack(trackPath)
			model.musicBrainzProposalGeneration = 3

			model.handleMusicBrainzProposalResultMessage(message)

			assert.Nil(t, model.pendingMusicBrainzProposal)
			assert.False(t, model.notificationModel.HasActiveNotifications())
			assert.Empty(t, model.logger.Logs())
		}

		model := newTestUI(t)
		seedLibraryTrack(model, trackPath)
		model.playlistModel.SetPlayingTrack(trackPath)
		model.musicBrainzProposalGeneration = 4
		model.handleMusicBrainzProposalResultMessage(musicBrainzProposalResultMessage{
			generation: 3,
			trackPath:  trackPath,
			metatags:   musicBrainzTestMetatags(),
			metadata:   musicBrainzTestMetadata(),
		})
		assert.Nil(t, model.pendingMusicBrainzProposal)
		assert.False(t, model.notificationModel.HasActiveNotifications())
		assert.Empty(t, model.logger.Logs())
	})

	t.Run("stale start cancels its lookup", func(t *testing.T) {
		t.Parallel()

		model := newTestUI(t)
		model.playlistModel.SetPlayingTrack(trackPath)
		model.musicBrainzProposalGeneration = 5
		cancelCalls := 0

		command := model.handleMusicBrainzProposalStartMessage(musicBrainzProposalStartMessage{
			generation:   4,
			trackPath:    trackPath,
			result:       make(chan musicBrainzProposalResultMessage, 1),
			lookupCancel: func() { cancelCalls++ },
		})

		assert.Nil(t, command)
		assert.Equal(t, 1, cancelCalls)
		assert.Nil(t, model.musicBrainzProposalCancel)
	})
}

func TestReviewMusicBrainzProposalKeyOpensPendingReview(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	trackPath := "/music/song.flac"
	metatags := musicBrainzTestMetatags()
	metadata := musicBrainzTestMetadata()
	model.pendingMusicBrainzProposal = &musicbrainzapi.Proposal{
		TrackPath: trackPath,
		Metatags:  metatags,
		Metadata:  metadata,
	}

	command := model.handleKeyPressMsg(tea.KeyPressMsg{Code: tea.KeyF9})

	assert.Nil(t, command)
	assert.Nil(t, model.pendingMusicBrainzProposal)
	assert.Equal(t, overlayMusicBrainz, model.openOverlay)
	assert.Equal(t, trackPath, model.musicBrainzModel.TrackPath())
	assert.Equal(t, trackPath, model.metatagsModel.TrackPath())

	rendered := testutil.StripANSI(model.musicBrainzModel.Render(80, 40))
	assert.Contains(t, rendered, "Old Title")
	assert.Contains(t, rendered, "Xtal")

	model.handleKeyPressMsg(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.Equal(t, overlayMetatags, model.openOverlay)
}

func TestHandleComponentActionReviewMusicBrainzProposal(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)
	trackPath := "/music/song.flac"
	model.pendingMusicBrainzProposal = &musicbrainzapi.Proposal{
		TrackPath: trackPath,
		Metatags:  musicBrainzTestMetatags(),
		Metadata:  musicBrainzTestMetadata(),
	}

	command := model.handleComponentAction(action.ReviewMusicBrainzProposalAction{})

	assert.Nil(t, command)
	assert.Nil(t, model.pendingMusicBrainzProposal)
	assert.Equal(t, overlayMusicBrainz, model.openOverlay)
	assert.Equal(t, trackPath, model.musicBrainzModel.TrackPath())
	assert.Equal(t, trackPath, model.metatagsModel.TrackPath())
}

func TestReviewMusicBrainzProposalKeyWithoutPendingIsNoOp(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiLibrary)

	model.handleKeyPressMsg(tea.KeyPressMsg{Code: tea.KeyF9})

	assert.Equal(t, overlayNone, model.openOverlay)
	assert.Empty(t, model.musicBrainzModel.TrackPath())
}

func TestQuitCancelsMusicBrainzProposal(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	cancelCalls := 0
	model.musicBrainzProposalCancel = func() { cancelCalls++ }

	_, command := model.Update(tea.KeyPressMsg{Mod: tea.ModCtrl, Code: 'd'})

	require.True(t, isTeaQuit(command))
	assert.Equal(t, 1, cancelCalls)
	assert.Nil(t, model.musicBrainzProposalCancel)
}
