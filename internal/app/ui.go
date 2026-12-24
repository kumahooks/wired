// Package ui implements the main tea model of the application.
package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/app/components/dialog"
	"wired/internal/app/components/footer"
	"wired/internal/app/components/initializing"
	"wired/internal/app/components/lastfm"
	"wired/internal/app/components/library"
	"wired/internal/app/components/librarystats"
	"wired/internal/app/components/logs"
	"wired/internal/app/components/metatags"
	"wired/internal/app/components/musicbrainz"
	"wired/internal/app/components/notification"
	"wired/internal/app/components/onboarding"
	"wired/internal/app/components/playlist"
	"wired/internal/app/components/progressbar"
	"wired/internal/app/components/whichkey"
	"wired/internal/core/appstate"
	"wired/internal/core/audio"
	"wired/internal/core/config"
	"wired/internal/core/cover"
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/scrobble"
	"wired/internal/core/terminal"
	"wired/internal/core/theme"
	"wired/internal/core/vault"
)

// UIModel holds the tea model state, primitives, and components.
type UIModel struct {
	// windowWidth and windowHeight are actual view space excluding borders.
	windowWidth  int
	windowHeight int

	// state decides what state the view is, essentially separating between initialization and idle.
	state uiState

	// openOverlay is the modal view overlay currently shown over the active state, if any.
	openOverlay uiOverlay

	// onboardingShown tracks whether the onboarding card was already offered this session.
	onboardingShown bool

	// keymaps are the shortcuts (default or user's) for the application's actions.
	keyMap keymap.KeyMap

	// theme is the resolved (default or user's) color palette shared with every component.
	theme theme.Theme

	// config is the shared config pointer.
	config *config.Config

	// configPersistable is true while the in-memory config came from a successful load.
	configPersistable bool

	// orchestratorContext is the application's context, used to propagate cancel everywhere else.
	orchestratorContext context.Context

	// logger is the shared centralized log service.
	logger *logging.Logger

	// library-related.
	library                    *audio.Library     // a pointer to the orchestrator's owned library data structure.
	libraryDiscoveryGeneration uint64             // tags the in-flight library discovery phase, incremented each time a phase starts.
	libraryDiscoveryCancel     context.CancelFunc // aborts the current discovery, if any.

	// player is a pointer to the orchestrator's owned audio player.
	player *audio.Player

	// last.fm scrobbling related.
	scrobbleClient           *scrobble.Client   // a pointer to the orchestrator's owned last.fm scrobble client.
	scrobbleTracker          scrobble.Tracker   // times the playing track against the scrobble rules.
	scrobbleAuthGeneration   uint64             // tags the in-flight last.fm auth, incremented each time one starts.
	scrobbleClientAuthCancel context.CancelFunc // aborts the current authentication, if any.

	// vaultStore is the orchestrator's owned secret store, persisting the last.fm session key.
	vaultStore *vault.Store

	appStateStore    *appstate.Store // the orchestrator's owned store for the volume, queue, and playback state persisted across runs.
	appStateRevision uint64          // orders state writes so a stale write never lands after a newer one.
	appStateLoaded   bool            // true once the restore point was reached or a state change asked for a write.
	appStateSaveCmds []tea.Cmd       // holds the save ticks queued by state changes.

	// isConfigLoading guards against double-triggering a config load while one is already in flight.
	isConfigLoading bool

	// playbackProgressGeneration tags the in-flight progress-bar tick chain, incremented each time a track starts playing.
	playbackProgressGeneration uint64

	metatagsGeneration uint64 // tags the running metatag read.
	isMetatagsSaving   bool   // true while a metatag write is running, freezing the keys.

	musicBrainzClient             *musicbrainzapi.Client // the orchestrator's owned MusicBrainz client.
	musicBrainzMetatagsGeneration uint64                 // tags the running MusicBrainz lookup, incremented each time one starts.
	musicBrainzMetatagsCancel     context.CancelFunc     // aborts the current MusicBrainz lookup, if any.

	musicBrainzProposalGeneration uint64                   // tags the running automatic MusicBrainz lookup, incremented each time one starts.
	musicBrainzProposalCancel     context.CancelFunc       // aborts the current automatic MusicBrainz lookup, if any.
	pendingMusicBrainzProposal    *musicbrainzapi.Proposal // the automatic proposal awaiting review, if any.

	// terminalFeatures tracks what the running terminal can render.
	terminalFeatures terminal.Features

	// coverManager coordinates album cover extraction, caching, and terminal transmission.
	coverManager *cover.Manager

	// expireNotificationCmds holds expire commands queued by PushNotification.
	expireNotificationCmds []tea.Cmd

	// Components models.
	initializationModel *initializing.Model
	libraryModel        *library.Model
	playlistModel       *playlist.Model
	logsModel           *logs.Model
	libraryStatsModel   *librarystats.Model
	lastfmModel         *lastfm.Model
	metatagsModel       *metatags.Model
	musicBrainzModel    *musicbrainz.Model
	whichkeyModel       *whichkey.Model
	notificationModel   *notification.Model
	dialogModel         *dialog.Model
	onboardingModel     *onboarding.Model
	footerModel         *footer.Model
	progressBarModel    *progressbar.Model
}

// New initializes the UIModel, which is basically the UI orchestrator of the application. It starts with the state
// `uiBootstrapping`, rendering nothing while the pipeline decides between the initialization screen (on error) and
// the idle UI. To avoid locking the user out of actions, default configs, keymaps, and styles are loaded at first.
func New(
	orchestratorCtx context.Context,
	logger *logging.Logger,
	defaultKeyMap keymap.KeyMap,
	config *config.Config,
	audioLibrary *audio.Library,
	player *audio.Player,
	scrobbleClient *scrobble.Client,
	musicBrainzClient *musicbrainzapi.Client,
	vaultStore *vault.Store,
	appStateStore *appstate.Store,
	publishMessage func(msg tea.Msg),
) (*UIModel, error) {
	model := &UIModel{
		state:               uiBootstrapping,
		keyMap:              defaultKeyMap,
		theme:               theme.Default(),
		config:              config,
		orchestratorContext: orchestratorCtx,
		logger:              logger,
		library:             audioLibrary,
		player:              player,
		scrobbleClient:      scrobbleClient,
		musicBrainzClient:   musicBrainzClient,
		vaultStore:          vaultStore,
		appStateStore:       appStateStore,
		coverManager:        cover.NewManager(),

		initializationModel: initializing.New(defaultKeyMap, logger),
		libraryModel:        library.New(defaultKeyMap),
		logsModel:           logs.New(defaultKeyMap, logger),
		libraryStatsModel:   librarystats.New(defaultKeyMap, audioLibrary),
		lastfmModel:         lastfm.New(defaultKeyMap, scrobbleClient),
		metatagsModel:       metatags.New(defaultKeyMap),
		musicBrainzModel:    musicbrainz.New(defaultKeyMap),
		whichkeyModel:       whichkey.New(),
		notificationModel:   notification.New(),
		dialogModel:         dialog.New(),
		onboardingModel:     onboarding.New(defaultKeyMap),
		footerModel:         footer.New(),
		progressBarModel:    progressbar.New(),
		playlistModel: playlist.New(defaultKeyMap, player, func(finishedTrackPath string) {
			publishMessage(trackEndedMessage{trackPath: finishedTrackPath})
		}),
	}

	model.whichkeyModel.SetBindings(model.commandBindingsFor(model.state))
	model.dialogModel.ApplyKeyMap(defaultKeyMap)
	model.applyIconModeToComponents()

	return model, nil
}

// Init is the first function that will be called. It returns an optional initial command. (bubbletea's own words)
func (model *UIModel) Init() tea.Cmd {
	model.isConfigLoading = true

	// Init starts with the config load and asks the terminal for its rendering features.
	return tea.Batch(configLoadCommand(configLoadOriginInit), terminalFeaturesQueryCommand())
}

// PushNotification queues a notification for display and schedules its expiry command.
func (model *UIModel) PushNotification(message string) {
	model.notificationModel.PushNotification(message)
	model.expireNotificationCmds = append(model.expireNotificationCmds, notificationExpireCommand())
}

// drainNotificationCmds hands over the expire commands queued and resets the queue.
func (model *UIModel) drainNotificationCmds() []tea.Cmd {
	commands := model.expireNotificationCmds
	model.expireNotificationCmds = nil

	return commands
}

func (model *UIModel) setState(state uiState) {
	model.state = state
	model.whichkeyModel.SetBindings(model.commandBindingsFor(state))
}

// setOpenOverlay sets the open view overlay state and pushes the cover fog state into the library view.
func (model *UIModel) setOpenOverlay(overlay uiOverlay) {
	model.openOverlay = overlay
	model.libraryModel.SetCoverFogged(overlay != overlayNone)
}

// commandBindingsFor compiles the bindings active for the given UI state.
func (model *UIModel) commandBindingsFor(state uiState) []action.Binding {
	// TODO: there will obviously be more actions and states... is this way really good enough?
	var bindings []action.Binding

	switch state {
	case uiLibrary:
		bindings = append(
			bindings,
			action.Binding{Keys: model.keyMap.Actions.ReloadConfig, Action: action.ReloadConfigAction{}},
			action.Binding{Keys: model.keyMap.Actions.LibraryStats, Action: action.OpenLibraryStatsAction{}},
			action.Binding{Keys: model.keyMap.Actions.Lastfm, Action: action.OpenLastfmAction{}},
			action.Binding{Keys: model.keyMap.Actions.Enqueue, Action: action.EnqueueAction{ClearBefore: false}},
			action.Binding{Keys: model.keyMap.Actions.EnqueueAndClear, Action: action.EnqueueAction{ClearBefore: true}},
			action.Binding{Keys: model.keyMap.Actions.Metatags, Action: action.OpenMetatagsAction{}},
			action.Binding{Keys: model.keyMap.Actions.ToggleMute, Action: action.ToggleVolumeMuteAction{}},
		)
	case uiPlaylist:
		bindings = append(
			bindings,
			action.Binding{Keys: model.keyMap.Actions.ReloadConfig, Action: action.ReloadConfigAction{}},
			action.Binding{Keys: model.keyMap.Actions.LibraryStats, Action: action.OpenLibraryStatsAction{}},
			action.Binding{Keys: model.keyMap.Actions.Lastfm, Action: action.OpenLastfmAction{}},
			action.Binding{Keys: model.keyMap.Actions.PopTrack, Action: action.PopTrackAction{}},
			action.Binding{Keys: model.keyMap.Actions.RepeatMode, Action: action.ToggleRepeatModeAction{}},
			action.Binding{Keys: model.keyMap.Actions.PlayMode, Action: action.TogglePlayModeAction{}},
			action.Binding{Keys: model.keyMap.Actions.ClearPlaylist, Action: action.ClearPlaylistAction{}},
			action.Binding{Keys: model.keyMap.Actions.Metatags, Action: action.OpenMetatagsAction{}},
			action.Binding{Keys: model.keyMap.Actions.ToggleMute, Action: action.ToggleVolumeMuteAction{}},
		)
	case uiLogs:
		bindings = append(
			bindings,
			action.Binding{Keys: model.keyMap.Actions.ReloadConfig, Action: action.ReloadConfigAction{}},
			action.Binding{Keys: model.keyMap.Actions.LibraryStats, Action: action.OpenLibraryStatsAction{}},
			action.Binding{Keys: model.keyMap.Actions.Lastfm, Action: action.OpenLastfmAction{}},
			action.Binding{Keys: model.keyMap.Actions.ToggleMute, Action: action.ToggleVolumeMuteAction{}},
		)
	}

	return bindings
}
