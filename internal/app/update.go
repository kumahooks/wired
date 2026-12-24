package ui

import (
	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/logging"
)

func (model *UIModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	var commands []tea.Cmd

	featuresChanged := foldTerminalFeatures(&model.terminalFeatures, message)

	switch message := message.(type) {
	// Initialization Step 1: Config loaded.
	case configLoadedMessage:
		model.isConfigLoading = false
		commands = append(commands, model.handleConfigLoadedMessage(message))
	// Initialization Step 2: Load library cache (if any).
	case initializationLoadLibraryCacheResultMessage:
		commands = append(commands, model.handleInitializationLoadLibraryCacheResult(message))

	// Config persistence: a config save settled.
	case configSaveResultMessage:
		commands = append(commands, model.handleConfigSaveResultMessage(message))

	// Application state persistence:
	// the persisted state has been read.
	case appStateLoadResultMessage:
		commands = append(commands, model.handleAppStateLoadResultMessage(message))
	// a state change burst settled and is ready to write.
	case appStateSaveTickMessage:
		commands = append(commands, model.handleAppStateSaveTickMessage(message))
	// a debounced state write settled.
	case appStateSaveResultMessage:
		commands = append(commands, model.handleAppStateSaveResultMessage(message))

	// Initialization screen: the config directory open request settled.
	case configDirectoryOpenResultMessage:
		commands = append(commands, model.handleConfigDirectoryOpenResultMessage(message))

	// Library discovery:
	// Step 1: discovering audio files at the library paths.
	case discoverFilesStartMessage:
		commands = append(commands, model.handleDiscoverFilesStartMessage(message))
	// Step 2.1: start parsing the discovered files' metatags.
	case discoverFilesResultMessage:
		commands = append(commands, model.handleDiscoverFilesResultMessage(message))
	// Step 2.2: metatag parsing running.
	case metatagParseStartMessage:
		commands = append(commands, model.handleMetatagParseStartMessage(message))
	// Step 2.3: file discovery and parsing is finished.
	case metatagParseResultMessage:
		commands = append(commands, model.handleMetatagParseResultMessage(message))
	// Step (generic): ticking discovery progress.
	case discoveryProgressTickMessage:
		commands = append(commands, model.handleDiscoveryProgressTickMessage(message))

	// Notification expiration routine: each push schedules its own expiry.
	case notificationExpireMessage:
		model.notificationModel.PruneExpired()

	// Playback:
	// the play or pause call answered by the player.
	case playbackResultMessage:
		commands = append(commands, model.handlePlaybackResultMessage(message))
	// the paused-track load answered by the player.
	case playbackLoadPausedResultMessage:
		commands = append(commands, model.handlePlaybackLoadPausedResultMessage(message))
	// the playlist's track-end routine reported a track finished playing.
	case trackEndedMessage:
		commands = append(commands, model.handleTrackEndedMessage(message))
	// ticking the progress bar while a track plays.
	case playbackProgressTickMessage:
		commands = append(commands, model.handlePlaybackProgressTickMessage(message))

	// Library covers:
	// an album's cover extraction settled.
	case coverLoadedMessage:
		commands = append(commands, model.handleCoverLoadedMessage(message))
	// an album's bitmap was encoded and is ready to write.
	case coverTransmittedMessage:
		commands = append(commands, model.handleCoverTransmittedMessage(message))
	// the bitmap reached the terminal, so the album's cells may render.
	case coverAppliedMessage:
		commands = append(commands, model.handleCoverAppliedMessage(message))

	// Metatags:
	// the tags of the track the card was opened for have been read.
	case metatagsLoadedMessage:
		commands = append(commands, model.handleMetatagsLoadedMessage(message))
	// the edited metatags of the card's track have been written and read again.
	case metatagsSavedMessage:
		commands = append(commands, model.handleMetatagsSavedMessage(message))
	// the MusicBrainz lookup started.
	case musicBrainzMetatagsStartMessage:
		commands = append(commands, model.handleMusicBrainzMetatagsStartMessage(message))
	// the MusicBrainz lookup settled.
	case musicBrainzMetatagsResultMessage:
		commands = append(commands, model.handleMusicBrainzMetatagsResultMessage(message))
	// the automatic MusicBrainz proposal lookup started.
	case musicBrainzProposalStartMessage:
		commands = append(commands, model.handleMusicBrainzProposalStartMessage(message))
	// the automatic MusicBrainz proposal lookup settled.
	case musicBrainzProposalResultMessage:
		commands = append(commands, model.handleMusicBrainzProposalResultMessage(message))

	// Last.fm messages.
	case lastfmGetTokenStartMessage:
		commands = append(commands, model.handleLastfmAuthGetTokenStartMessage(message))
	case lastfmGetTokenResultMessage:
		commands = append(commands, model.handleLastfmAuthGetTokenResultMessage(message))
	case lastfmGetSessionStartMessage:
		commands = append(commands, model.handleLastfmAuthGetSessionStartMessage(message))
	case lastfmGetSessionResultMessage:
		commands = append(commands, model.handleLastfmAuthGetSessionResultMessage(message))
	case nowPlayingResultMessage:
		commands = append(commands, model.handleNowPlayingResultMessage(message))
	case scrobbleResultMessage:
		commands = append(commands, model.handleScrobbleResultMessage(message))

	// Secret vault:
	// the secret store probe settled.
	case vaultProbeResultMessage:
		commands = append(commands, model.handleVaultProbeResultMessage(message))
	// the stored last.fm session has been read.
	case vaultSessionLoadResultMessage:
		commands = append(commands, model.handleVaultSessionLoadResultMessage(message))
	// a last.fm vault write or delete finished.
	case vaultWriteResultMessage:
		commands = append(commands, model.handleVaultWriteResultMessage(message))

	// Metatags edit inputs blink their virtual cursor through this message.
	// TODO: like the spinner, maybe this needs a per-owner routing...
	case cursor.BlinkMsg:
		if model.openOverlay == overlayMetatags && model.metatagsModel.IsEditing() {
			commands = append(commands, model.handleComponentAction(model.metatagsModel.HandleMessage(message)))
		}

	// Spinner frames are forwarded to the component owning the running spinner.
	case spinner.TickMsg:
		if command := model.lastfmModel.UpdateSpinner(message); command != nil {
			commands = append(commands, command)
		}
		if command := model.musicBrainzModel.UpdateSpinner(message); command != nil {
			commands = append(commands, command)
		}

	// Tea commands are below.
	case tea.WindowSizeMsg:
		if command := model.handleWindowResize(message); command != nil {
			commands = append(commands, command)
		}
	case tea.KeyPressMsg:
		if command := model.handleKeyPressMsg(message); command != nil {
			commands = append(commands, command)
		}
	case tea.PasteMsg:
		if model.openOverlay == overlayMetatags && model.metatagsModel.IsEditing() && !model.isMetatagsSaving {
			commands = append(commands, model.handleComponentAction(model.metatagsModel.HandleMessage(message)))
		}
	}

	// Notification expiration: drain expire commands queued, if any.
	commands = append(commands, model.drainNotificationCmds()...)

	// Application state persistence drains the save ticks queued by state changes, if any.
	commands = append(commands, model.drainAppStateSaveCmds()...)

	// The logs view reads a fresh logger snapshot on every update while active.
	if model.state == uiLogs {
		model.logsModel.Refresh()
	}

	// A terminal feature message can change the cover support or cell size.
	if featuresChanged {
		if _, isResize := message.(tea.WindowSizeMsg); isResize {
			model.invalidateCoverTransmissions()
			commands = append(commands, terminalSizeQueryCommand())
		}

		commands = append(commands, model.reconcileCovers())
	}

	return model, tea.Batch(commands...)
}

// cancelCurrentLibraryDiscovery aborts the current library discovery, if any, so its goroutine exits and stops feeding the waiter.
func (model *UIModel) cancelCurrentLibraryDiscovery() {
	if model.libraryDiscoveryCancel != nil {
		model.libraryDiscoveryCancel()
		model.libraryDiscoveryCancel = nil
	}
}

// cancelCurrentLastfmAuthentication aborts the current last.fm authentication, if any, so its request goroutine can exit.
func (model *UIModel) cancelCurrentLastfmAuthentication() {
	if model.scrobbleClientAuthCancel != nil {
		model.scrobbleClientAuthCancel()
		model.scrobbleClientAuthCancel = nil
	}
}

// cancelCurrentMusicBrainzMetatags aborts the current MusicBrainz lookup, if any, so its request goroutine can exit.
func (model *UIModel) cancelCurrentMusicBrainzMetatags() {
	if model.musicBrainzMetatagsCancel != nil {
		model.musicBrainzMetatagsCancel()
		model.musicBrainzMetatagsCancel = nil
	}
}

// invalidateMusicBrainzMetatags cancels any pending lookup and tags its start and result messages as stale.
func (model *UIModel) invalidateMusicBrainzMetatags() {
	model.cancelCurrentMusicBrainzMetatags()
	model.musicBrainzMetatagsGeneration++
}

// cancelCurrentMusicBrainzProposal aborts the current automatic MusicBrainz lookup, if any, so its goroutine can exit.
func (model *UIModel) cancelCurrentMusicBrainzProposal() {
	if model.musicBrainzProposalCancel != nil {
		model.musicBrainzProposalCancel()
		model.musicBrainzProposalCancel = nil
	}
}

// invalidateMusicBrainzProposal cancels any automatic lookup, discards its pending proposal, and tags results as stale.
func (model *UIModel) invalidateMusicBrainzProposal() {
	model.cancelCurrentMusicBrainzProposal()
	model.musicBrainzProposalGeneration++
	model.pendingMusicBrainzProposal = nil
}

func (model *UIModel) handleWindowResize(message tea.WindowSizeMsg) tea.Cmd {
	model.windowWidth = message.Width
	model.windowHeight = message.Height
	model.libraryModel.SetViewport(model.windowWidth, model.contentHeight())

	return nil
}

// handleKeyPressMsg is responsible for managing every keyboard action in the program. Quit is a global keybind.
func (model *UIModel) handleKeyPressMsg(message tea.KeyPressMsg) tea.Cmd {
	if isModifierOnlyKey(message) {
		return nil
	}

	// TODO: running metatag saves can be interrupted midway and potentially screw things up...
	if key.Matches(message, model.keyMap.Quit) {
		model.cancelCurrentLibraryDiscovery()
		model.cancelCurrentLastfmAuthentication()
		model.cancelCurrentMusicBrainzMetatags()
		model.cancelCurrentMusicBrainzProposal()

		return tea.Quit
	}

	if model.state == uiBootstrapping {
		return nil
	}

	// The confirm dialog, while open, consumes every key so the underlying screen stays frozen.
	if model.dialogModel.IsOpen() {
		return model.handleComponentAction(model.dialogModel.HandleMessage(message))
	}

	// A metatag write freezes the keys.
	if model.isMetatagsSaving {
		return nil
	}

	// The onboarding card toggles from any screen that no other modal owns.
	if key.Matches(message, model.keyMap.ToggleOnboarding) {
		return model.handleComponentAction(action.ToggleOnboardingAction{})
	}

	// The view overlays are modal too, consuming every key while open.
	if model.openOverlay != overlayNone {
		if model.openOverlay == overlayMusicBrainz {
			return model.handleComponentAction(model.musicBrainzModel.HandleMessage(message))
		}

		if model.openOverlay == overlayMetatags && model.metatagsModel.IsEditing() {
			return model.handleComponentAction(model.metatagsModel.HandleMessage(message))
		}

		if key.Matches(message, model.keyMap.GoBack) {
			if model.openOverlay == overlayMetatags {
				model.invalidateMusicBrainzMetatags()
			}

			model.setOpenOverlay(overlayNone)
			return nil
		}

		switch model.openOverlay {
		case overlayLibraryStats:
			return model.handleComponentAction(model.libraryStatsModel.HandleMessage(message))
		case overlayLastfm:
			return model.handleComponentAction(model.lastfmModel.HandleMessage(message))
		case overlayMetatags:
			return model.handleComponentAction(model.metatagsModel.HandleMessage(message))
		case overlayOnboarding:
			return model.handleComponentAction(model.onboardingModel.HandleMessage(message))
		}

		return nil
	}

	// The init screen is "unskippable": user must click the "proceed" button to close it.
	if model.state == uiInitializing {
		return model.handleComponentAction(model.initializationModel.HandleMessage(message))
	}

	// The action (whichkey) catalogue takes priority over every "normal" action.
	if key.Matches(message, model.keyMap.OpenActions) || model.whichkeyModel.IsVisible() {
		return model.handleComponentAction(model.whichkeyModel.HandleMessage(message))
	}

	// The pending MusicBrainz proposal opens its review card from any normal screen.
	if key.Matches(message, model.keyMap.ReviewMusicBrainzProposal) {
		return model.handleComponentAction(action.ReviewMusicBrainzProposalAction{})
	}

	// Screen quick movements.
	if key.Matches(message, model.keyMap.ViewLibrary) {
		return model.handleComponentAction(action.OpenLibraryAction{})
	}
	if key.Matches(message, model.keyMap.ViewPlaylist) {
		return model.handleComponentAction(action.OpenPlaylistAction{})
	}
	if key.Matches(message, model.keyMap.ViewLogs) {
		return model.handleComponentAction(action.OpenLogsAction{})
	}

	// Playback keys work wherever the footer renders.
	if model.isFooterVisible() {
		if key.Matches(message, model.keyMap.PlayPauseLoaded) {
			return model.handleComponentAction(action.PlayPauseLoadedAction{})
		}
		if key.Matches(message, model.keyMap.VolumeUp) {
			return model.handleComponentAction(action.VolumeUpAction{})
		}
		if key.Matches(message, model.keyMap.VolumeDown) {
			return model.handleComponentAction(action.VolumeDownAction{})
		}
	}

	// Screen-specific keybinds.
	if model.state == uiLibrary {
		return model.handleComponentAction(model.libraryModel.HandleMessage(message))
	}
	if model.state == uiPlaylist {
		playModeKey := model.playlistModel.PlayModeKey()
		repeatModeKey := model.playlistModel.RepeatModeKey()

		command := model.handleComponentAction(model.playlistModel.HandleMessage(message))

		if playModeKey != model.playlistModel.PlayModeKey() || repeatModeKey != model.playlistModel.RepeatModeKey() {
			model.requestAppStateSave()
		}

		return command
	}
	if model.state == uiLogs {
		return model.handleComponentAction(model.logsModel.HandleMessage(message))
	}

	return nil
}

// handleComponentAction dispatches an action returned by a component.
func (model *UIModel) handleComponentAction(act action.Action) tea.Cmd {
	switch act := act.(type) {
	// Librarystats screen actions.
	case action.DiscoverLibraryFullAction:
		model.cancelCurrentLibraryDiscovery()

		// A full rediscovery builds a fresh library, and the orchestrator's library is swapped in only when the whole pipeline succeeds.
		model.libraryDiscoveryGeneration++
		return discoverFilesStartCommand(
			model.orchestratorContext,
			model.libraryDiscoveryGeneration,
			model.config.LibrariesPaths,
			audio.NewLibrary(),
			false,
		)
	case action.DiscoverLibraryNewAction:
		model.cancelCurrentLibraryDiscovery()

		// An incremental scan re-discovers into a library seeded with value copies of the current files.
		seedLibrary := audio.NewLibrary()
		for path, audioFile := range model.library.File {
			copiedAudioFile := *audioFile
			seedLibrary.File[path] = &copiedAudioFile
		}

		model.libraryDiscoveryGeneration++
		return discoverFilesStartCommand(
			model.orchestratorContext,
			model.libraryDiscoveryGeneration,
			model.config.LibrariesPaths,
			seedLibrary,
			true,
		)

	// Initialization screen actions.
	case action.ReloadConfigFromInitAction:
		model.cancelCurrentLibraryDiscovery()

		if model.isConfigLoading {
			return nil
		}
		model.isConfigLoading = true

		model.logger.Append(logging.LevelInfo, "reloading config...")

		return configLoadCommand(configLoadOriginInit)
	case action.OpenConfigDirectoryAction:
		return openConfigDirectoryCommand()
	case action.ProceedFromInitAction:
		model.logger.Append(logging.LevelInfo, "proceeding without libraries")

		model.cancelCurrentLibraryDiscovery()
		model.setState(uiPlaylist)
		model.openOnboardingIfPending()

		return nil

	// UI movement actions.
	case action.OpenLibraryAction:
		model.setState(uiLibrary)
		return model.reconcileCovers()
	case action.LibrarySelectionChangedAction:
		return model.reconcileCovers()
	case action.OpenPlaylistAction:
		model.setState(uiPlaylist)
		return nil
	case action.OpenLogsAction:
		model.setState(uiLogs)
		model.logsModel.Open()

		return nil
	case action.OpenLibraryStatsAction:
		model.setOpenOverlay(overlayLibraryStats)
		model.libraryStatsModel.Open()
		return nil
	case action.OpenLastfmAction:
		model.setOpenOverlay(overlayLastfm)
		model.lastfmModel.Open()
		return nil
	case action.OpenMetatagsAction:
		return model.handleOpenMetatagsAction()
	case action.ToggleOnboardingAction:
		model.toggleOnboarding()
		return nil
	case action.ReviewMusicBrainzProposalAction:
		return model.handleReviewMusicBrainzProposalAction()

	// Metatags actions.
	case action.MetatagsSaveAction:
		return model.handleMetatagsSaveAction(act.TrackPath, audio.Metatags(act.Changes))
	case action.MetatagsValidationFailedAction:
		for _, message := range act.Messages {
			model.PushNotification(message)
		}

		return act.Command
	case action.MusicBrainzMetatagsAction:
		return model.handleMusicBrainzMetatagsAction()
	case action.MusicBrainzMetatagsCancelAction:
		return model.handleMusicBrainzMetatagsCancelAction()

	// Playlist enqueue and pop actions.
	case action.EnqueueAction:
		target, hasTarget := model.libraryModel.EnqueueSelected()
		if !hasTarget {
			model.PushNotification("there is nothing under the cursor to enqueue w_w")

			return nil
		}

		return model.handlePlaylistEnqueueAction(target, act.ClearBefore)
	case action.PopTrackAction:
		return model.handlePopTrackAction()
	case action.ClearPlaylistAction:
		return model.handleClearPlaylistAction()
	case action.ToggleRepeatModeAction:
		model.playlistModel.CycleRepeatMode()
		model.requestAppStateSave()
		return nil
	case action.TogglePlayModeAction:
		model.playlistModel.CyclePlayMode()
		model.requestAppStateSave()
		return nil
	case action.PlayOrPauseAction:
		return model.handlePlayOrPauseAction()
	case action.PlayPauseLoadedAction:
		return model.handlePlayPauseLoadedAction()

	// Volume actions.
	case action.VolumeUpAction:
		return model.handleVolumeUpAction()
	case action.VolumeDownAction:
		return model.handleVolumeDownAction()
	case action.ToggleVolumeMuteAction:
		return model.handleToggleVolumeMuteAction()

	// Last.fm actions.
	case action.LastfmAuthGetTokenAction:
		model.cancelCurrentLastfmAuthentication()

		model.scrobbleAuthGeneration++
		return lastfmGetTokenStartCommand(model.orchestratorContext, model.scrobbleAuthGeneration, model.scrobbleClient)
	case action.LastfmAuthAbortGetTokenAction:
		return model.handleLastfmAuthAbortGetTokenAction()
	case action.LastfmAuthClearSessionAction:
		return model.handleLastfmAuthClearSessionAction()

	// Whichkey specific actions.
	case action.ReloadConfigAction:
		model.cancelCurrentLibraryDiscovery()

		if model.isConfigLoading {
			return nil
		}
		model.isConfigLoading = true

		return configLoadCommand(configLoadOriginUser)

	// Miscellaneous stuff.
	case nil, action.NoAction:
		return nil
	case action.QuitAction:
		model.cancelCurrentLibraryDiscovery()
		model.cancelCurrentLastfmAuthentication()
		model.cancelCurrentMusicBrainzMetatags()
		model.cancelCurrentMusicBrainzProposal()

		return tea.Quit
	case action.OpenConfirmDialogAction:
		model.dialogModel.Open(act.Text, act.ConfirmLabel, act.CancelLabel, act.ConfirmAction)
		return nil
	case action.DisableOnboardingAction:
		model.setOpenOverlay(overlayNone)

		// A config that failed to load is never written back.
		if !model.configPersistable {
			model.PushNotification("the config did not load, so the onboarding cannot be disabled")
			return nil
		}

		model.config.ShowOnboarding = false
		return configSaveCommand(*model.config)
	case action.ActionCommand:
		return act.Command
	default:
		return nil
	}
}

// isModifierOnlyKey reports whether the key press is a bare modifier.
func isModifierOnlyKey(keyPress tea.KeyPressMsg) bool {
	switch keyPress.Code {
	case tea.KeyLeftShift, tea.KeyRightShift,
		tea.KeyLeftCtrl, tea.KeyRightCtrl,
		tea.KeyLeftAlt, tea.KeyRightAlt,
		tea.KeyLeftSuper, tea.KeyRightSuper,
		tea.KeyLeftHyper, tea.KeyRightHyper,
		tea.KeyLeftMeta, tea.KeyRightMeta:
		return true
	}

	return false
}
