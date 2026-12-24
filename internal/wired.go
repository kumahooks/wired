// Package wired defines the main orchestrator of the application and its primitives.
package wired

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"

	"wired/internal/app"
	"wired/internal/core/appstate"
	"wired/internal/core/audio"
	"wired/internal/core/broker"
	"wired/internal/core/config"
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/scrobble"
	"wired/internal/core/vault"
)

// WiredOrchestrator holds the whole application state. It is kinda like "game state": config, library, playlist, UI, and
// other domain states live here.
type WiredOrchestrator struct {
	// these are used for propagating cancels to the UIModel's contexts.
	cancelContext  context.Context
	cancelFunction context.CancelFunc

	// teaProgram is a reference to the tea program, a result from `tea.NewProgram`.
	teaProgram atomic.Pointer[tea.Program]

	// events carries tea.Msg values to the running tea program.
	events *broker.Broker[tea.Msg]

	// uiModel is the tea's UI, which has it's own lifecycle methods (Init, Update, View) following bubbletea Elm architecture.
	uiModel *ui.UIModel

	// logger is the centralized in-memory log service shared with the UI and services.
	logger *logging.Logger

	// config is the loaded application's config, either the defaults or the users. the initialization pipeline updates
	// this to the user's if it's a valid config schema. this is shared with uiModel so UI components can change config.
	config *config.Config

	// library holds the reference to the user's loaded audio files, and is shared with uiModel.
	library *audio.Library

	// scrobbleClient holds the reference to the last.fm API client (dealing with scrobbling), and is shared with uiModel.
	scrobbleClient *scrobble.Client

	// musicBrainzClient holds the reference to the MusicBrainz API client, and is shared with uiModel.
	musicBrainzClient *musicbrainzapi.Client

	// vaultStore holds the reference to the secret store, and is shared with uiModel.
	vaultStore *vault.Store

	// appStateStore persists the volume, queue, and playback state across runs, and is shared with uiModel.
	appStateStore *appstate.Store

	// player is the audio player, running the in-process beep engine.
	player *audio.Player
}

// New initializes the WiredOrchestrator structure.
func New(ctx context.Context) (*WiredOrchestrator, error) {
	orchestrator := &WiredOrchestrator{}

	// Store a cancel context mainly just to shutdown cleanly.
	orchestrator.cancelContext, orchestrator.cancelFunction = context.WithCancel(ctx)

	// Loads the default configs and keymaps, so the user is not left stuck in case their custom config is broken.
	configDefaults := config.Defaults()
	defaultKeyMap, err := keymap.New(configDefaults.Keybinds)
	if err != nil {
		return nil, fmt.Errorf("[wired:New] build default keymap: %w", err)
	}
	orchestrator.logger = logging.New()
	orchestrator.config = &configDefaults
	orchestrator.library = audio.NewLibrary()
	orchestrator.player = audio.StartPlayer(orchestrator.cancelContext)
	orchestrator.scrobbleClient = scrobble.New()
	orchestrator.musicBrainzClient = musicbrainzapi.New(orchestrator.logger)
	orchestrator.musicBrainzClient.Configure(
		configDefaults.Metatag.MusicBrainzURL,
		configDefaults.Metatag.MusicBrainzMirrorURL,
		configDefaults.Metatag.MusicBrainzMirrorToken,
	)
	orchestrator.vaultStore = vault.New()
	orchestrator.appStateStore = appstate.New()
	orchestrator.events = broker.New[tea.Msg]()

	// This is the event draining goroutine, responsible for forwarding every published message into the program's Send.
	go func() {
		for message := range orchestrator.events.Subscribe(orchestrator.cancelContext) {
			if teaProgram := orchestrator.teaProgram.Load(); teaProgram != nil {
				teaProgram.Send(message)
			}
		}
	}()

	// UI's model is created as per bubbletea pattern. It includes a reference to every UI component in the application.
	uiModel, err := ui.New(
		orchestrator.cancelContext,
		orchestrator.logger,
		defaultKeyMap,
		orchestrator.config,
		orchestrator.library,
		orchestrator.player,
		orchestrator.scrobbleClient,
		orchestrator.musicBrainzClient,
		orchestrator.vaultStore,
		orchestrator.appStateStore,
		orchestrator.Publish,
	)
	if err != nil {
		orchestrator.cancelFunction()
		orchestrator.cancelFunction = nil

		orchestrator.player.Close()
		orchestrator.player = nil

		return nil, err
	}
	orchestrator.uiModel = uiModel

	return orchestrator, nil
}

// Run creates and runs the bubbletea terminal program based on the initialized UIModel.
func (orchestrator *WiredOrchestrator) Run() (tea.Model, error) {
	orchestrator.teaProgram.Store(tea.NewProgram(orchestrator.uiModel, tea.WithContext(orchestrator.cancelContext)))

	model, err := orchestrator.teaProgram.Load().Run()
	return model, err
}

// Config returns the currently loaded config.
func (orchestrator *WiredOrchestrator) Config() *config.Config {
	return orchestrator.config
}

// Publish pushes a tea.Msg into the broker for its drain goroutine to forward to the running tea program.
func (orchestrator *WiredOrchestrator) Publish(message tea.Msg) {
	orchestrator.events.Publish(message)
}

// Shutdown writes the final application state, cancels the orchestrator context, shuts the event broker down, then closes
// the player.
func (orchestrator *WiredOrchestrator) Shutdown() {
	if orchestrator.uiModel != nil {
		if err := orchestrator.uiModel.FlushAppState(); err != nil {
			log.Printf("[wired:Shutdown] save application state: %v", err)
		}
	}

	if orchestrator.cancelFunction != nil {
		orchestrator.cancelFunction()
	}

	if orchestrator.events != nil {
		orchestrator.events.Shutdown()
	}

	if orchestrator.player != nil {
		orchestrator.player.Close()
		orchestrator.player = nil
	}
}
