package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"wired/internal/app/components/footer"
	"wired/internal/app/components/library"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/scrobble"
	"wired/internal/core/theme"
)

// handleConfigLoadedMessage processes a configLoadedMessage. Every config-load step is recorded as logs, while warnings
// and success being additionally pushed as notifications for user-initiated reloads.
func (model *UIModel) handleConfigLoadedMessage(message configLoadedMessage) tea.Cmd {
	model.configPersistable = message.err == nil

	if message.err != nil {
		model.logger.Append(logging.LevelWarning, message.err.Error())

		if message.origin == configLoadOriginInit {
			model.showInitializationScreen()
			model.initializationModel.SetConfigError()
		} else {
			model.PushNotification(message.err.Error())
		}

		return nil
	}

	if message.isConfigDefaults {
		model.logger.Append(logging.LevelInfo, "no config file found, loading one using defaults~")
	}

	// Publish the loaded config through the shared pointer so the orchestrator and the UI see the same values.
	*model.config = *message.config
	if !model.config.Metatag.MusicBrainzAutoLookup {
		model.invalidateMusicBrainzProposal()
	}
	model.musicBrainzClient.Configure(
		model.config.Metatag.MusicBrainzURL,
		model.config.Metatag.MusicBrainzMirrorURL,
		model.config.Metatag.MusicBrainzMirrorToken,
	)
	model.applyIconModeToComponents()
	model.libraryStatsModel.SetLibraryPaths(model.config.LibrariesPaths)
	model.footerModel.SetAppName(model.config.Title)
	model.logger.Append(logging.LevelInfo, "config loaded successfully~")

	// Load and apply the config's loaded theme.
	model.logger.Append(logging.LevelInfo, "loading themes...")
	model.theme = theme.New(model.config.Theme)
	model.applyThemeToComponents()
	model.logger.Append(logging.LevelInfo, "theme loaded successfully~")

	// Parse and apply the config's loaded keybinds.
	model.logger.Append(logging.LevelInfo, "resolving keybindings...")
	resolvedKeyMap, keymapErr := keymap.New(model.config.Keybinds)
	if keymapErr != nil {
		return model.handleConfigLoadedKeymapError(message.origin, keymapErr)
	}

	model.keyMap = resolvedKeyMap
	model.applyKeyMapToComponents()

	model.logger.Append(logging.LevelInfo, "keybindings loaded successfully~")

	// If the user has any invalid path in its config, report it.
	if len(message.invalidLibraryPaths) > 0 {
		pluralSuffix := ""
		if len(message.invalidLibraryPaths) > 1 {
			pluralSuffix = "s"
		}

		warning := fmt.Sprintf(
			"invalid path%s found (╥﹏╥): %s",
			pluralSuffix,
			strings.Join(message.invalidLibraryPaths, ", "),
		)
		model.logger.Append(logging.LevelWarning, warning)

		if message.origin == configLoadOriginUser {
			model.PushNotification(warning)
		}
	}

	// The initialization pipeline continues into the library cache load, and the secret store probe.
	if message.origin == configLoadOriginInit {
		return tea.Batch(
			initializationLoadLibraryCacheCommand(),
			vaultProbeCommand(model.orchestratorContext, model.vaultStore, model.config.UnsafeSecretVaultFallback),
		)
	}

	// For a user config reload push notification for the success.
	model.PushNotification("config loaded successfully~")

	return nil
}

// handleConfigLoadedKeymapError handles keymap.New failing during a config load. The failure is always logged.
func (model *UIModel) handleConfigLoadedKeymapError(origin configLoadOrigin, keymapErr error) tea.Cmd {
	if origin == configLoadOriginInit {
		model.showInitializationScreen()

		model.logger.Append(logging.LevelWarning, keymapErr.Error())
		model.logger.Append(
			logging.LevelWarning,
			"keybindings failed to load, fallbacking to previous bindings x_x",
		)

		model.initializationModel.SetConfigError()
		return nil
	}

	failedMessage := fmt.Sprintf("keybindings failed to load: %s", keymapErr.Error())
	keptMessage := "keeping previous keybindings x_x"

	model.logger.Append(logging.LevelWarning, failedMessage)
	model.logger.Append(logging.LevelWarning, keptMessage)
	model.PushNotification(failedMessage)
	model.PushNotification(keptMessage)

	return nil
}

// handleInitializationLoadLibraryCacheResult routes the user depending on whether a library cache exists. A cache hit
// moves straight to idle. A cache miss, when there are valid library paths, resolves the startup silently so the user
// is taken to the idle UI (they can discover files later on). If no valid library path exists, it is treated as a
// config error since there is nothing to discover, so the initialization screen is shown.
func (model *UIModel) handleInitializationLoadLibraryCacheResult(
	message initializationLoadLibraryCacheResultMessage,
) tea.Cmd {
	if message.err != nil {
		model.PushNotification("there was an error when trying to load the library cache... q_q")
	}

	// if there are files in the cache treat as success and proceed to the library screen.
	if message.library.FilesCount() > 0 {
		model.library.File = message.library.File

		model.libraryStatsModel.ComputeStats()
		model.adoptCatalog(audio.BuildCatalog(model.library))

		model.setState(uiLibrary)
		model.openOnboardingIfPending()

		return tea.Batch(model.reconcileCovers(), appStateLoadCommand(model.appStateStore, true))
	}

	// without any cache, show to the user warnings/errors if any, and let them proceed if willing.
	if len(model.config.LibrariesPaths) > 0 {
		model.logger.Append(
			logging.LevelWarning,
			"no songs found, you might want to discover them later~",
		)
	} else {
		model.logger.Append(logging.LevelWarning, "no library paths found ;_;")
		model.initializationModel.SetConfigError()
	}

	model.showInitializationScreen()
	return appStateLoadCommand(model.appStateStore, false)
}

// handleConfigSaveResultMessage reports the config persist outcome as a notification.
func (model *UIModel) handleConfigSaveResultMessage(message configSaveResultMessage) tea.Cmd {
	if message.err != nil {
		model.PushNotification(fmt.Sprintf("could not save the config: %s", message.err))
		return nil
	}

	model.PushNotification("the onboarding will not show on startup again~")

	return nil
}

// handleConfigDirectoryOpenResultMessage reports a failed file manager launch on the initialization log.
func (model *UIModel) handleConfigDirectoryOpenResultMessage(message configDirectoryOpenResultMessage) tea.Cmd {
	if message.err != nil {
		model.logger.Append(logging.LevelWarning, message.err.Error())
	}

	return nil
}

// handleAppStateLoadResultMessage applies the persisted volume and modes, then the queue and playback when a library
// was available to resolve them, while reporting a failed read.
func (model *UIModel) handleAppStateLoadResultMessage(message appStateLoadResultMessage) tea.Cmd {
	model.appStateLoaded = true

	if message.err != nil {
		model.PushNotification(fmt.Sprintf("could not restore the last application state: %s", message.err))
		return nil
	}

	if message.state == nil {
		return nil
	}

	return model.restoreAppState(message.state, message.restoreQueue)
}

// handleAppStateSaveTickMessage writes the state when the burst that scheduled it is still the newest.
func (model *UIModel) handleAppStateSaveTickMessage(message appStateSaveTickMessage) tea.Cmd {
	if message.revision != model.appStateRevision {
		return nil
	}

	return appStateSaveCommand(model.appStateStore, message.revision, model.appStateSnapshot())
}

// handleAppStateSaveResultMessage surfaces a failed state write as a notification.
func (model *UIModel) handleAppStateSaveResultMessage(message appStateSaveResultMessage) tea.Cmd {
	if message.err != nil {
		model.PushNotification(fmt.Sprintf("could not save the application state: %s", message.err))
	}

	return nil
}

// handlePlaybackLoadPausedResultMessage shows the restored track as paused once the player confirms the load.
func (model *UIModel) handlePlaybackLoadPausedResultMessage(message playbackLoadPausedResultMessage) tea.Cmd {
	if errors.Is(message.err, audio.ErrBusy) {
		return nil
	}

	if message.err != nil {
		model.PushNotification(fmt.Sprintf("could not restore the paused track x_x: %v", message.err))
		model.setPlaybackToIdle()
		model.requestAppStateSave()

		return nil
	}

	// A user action during the load should own the state, so a stale load only drops the orphan track it left in the player.
	playingPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	if !hasPlayingTrack || playingPath != message.filePath {
		if model.player.HoldsTrack(message.filePath) {
			model.player.Stop()
			model.setPlaybackToIdle()
			model.requestAppStateSave()
		}

		return nil
	}

	// The player may have been resumed after the load answered. The playback result owns the UI in that case.
	if !model.player.HoldsTrack(message.filePath) || !model.player.IsPaused() {
		return nil
	}

	model.footerModel.SetMode(footer.ModePaused)
	model.footerModel.SetTrackTitle(message.trackTitle)
	model.syncProgressBar()
	model.playbackProgressGeneration++

	return nil
}

// handleDiscoverFilesStartMessage stores the discovery's cancel func so reload/quit can abort the current discovery,
// seeds the live counter at zero, and starts both the progress tick chain and the result waiter.
func (model *UIModel) handleDiscoverFilesStartMessage(message discoverFilesStartMessage) tea.Cmd {
	if len(model.config.LibrariesPaths) == 0 {
		model.PushNotification("there is no library path to scan w_w")
		return nil
	}

	model.PushNotification("starting library discovery...")
	model.libraryDiscoveryCancel = message.discoveryCancel
	model.libraryDiscoveryGeneration = message.generation
	model.libraryStatsModel.StartDiscovery()

	return tea.Batch(
		discoveryProgressTickCommand(message.progress, message.generation),
		waitForDiscoverResultCommand(message.result),
	)
}

// handleDiscoveryProgressTickMessage pulls the discovery progress reporter into the library stats view and schedules
// the next tick. Ticks from old tick chains or a finished discovery are dropped, ending that chain.
func (model *UIModel) handleDiscoveryProgressTickMessage(message discoveryProgressTickMessage) tea.Cmd {
	if message.generation != model.libraryDiscoveryGeneration || model.libraryDiscoveryCancel == nil {
		return nil
	}

	model.libraryStatsModel.SetProgress(message.progress)

	return discoveryProgressTickCommand(message.progress, message.generation)
}

// handleDiscoverFilesResultMessage finalizes the file discovery routine and hands the discovered library over to the
// metatag parsing.
func (model *UIModel) handleDiscoverFilesResultMessage(message discoverFilesResultMessage) tea.Cmd {
	if message.generation != model.libraryDiscoveryGeneration {
		return nil
	}

	if message.err != nil {
		model.libraryDiscoveryCancel = nil
		model.libraryStatsModel.FinishDiscovery()

		return nil
	}

	if message.progress.DiscoveredCount() == 0 {
		if message.onlyNew {
			model.PushNotification("no new files have been found~")
		}

		model.libraryDiscoveryCancel = nil
		model.libraryStatsModel.FinishDiscovery()

		return nil
	}

	parseContext, parseCancel := context.WithCancel(model.orchestratorContext)
	model.libraryDiscoveryCancel = parseCancel

	// The parse goroutine works on a snapshot of the library's files and never touches the library's maps.
	var snapshotFiles []*audio.AudioFile
	if message.onlyNew {
		snapshotFiles = message.library.UntaggedFiles()
	} else {
		snapshotFiles = make([]*audio.AudioFile, 0, len(message.library.File))
		for _, audioFile := range message.library.File {
			snapshotFiles = append(snapshotFiles, audioFile)
		}
	}

	message.progress.SetDiscoveryDone()

	return parseFilesMetatagStartCommand(
		parseContext,
		model.libraryDiscoveryGeneration,
		message.library,
		snapshotFiles,
		message.progress,
	)
}

// handleMetatagParseStartMessage arms the progress tick chain and the result waiter under the parse's generation,
// which the discovery result handler already registered alongside the parse's cancel func.
func (model *UIModel) handleMetatagParseStartMessage(message metatagParseStartMessage) tea.Cmd {
	if message.generation != model.libraryDiscoveryGeneration {
		return nil
	}

	model.libraryStatsModel.SetProgress(message.progress)

	return tea.Batch(
		discoveryProgressTickCommand(message.progress, message.generation),
		waitForMetatagResultCommand(message.result),
	)
}

// handleMetatagParseResultMessage finalizes the metatag parse and hands the library over to the catalog rebuild.
func (model *UIModel) handleMetatagParseResultMessage(message metatagParseResultMessage) tea.Cmd {
	if message.generation != model.libraryDiscoveryGeneration {
		return nil
	}

	if message.err != nil {
		model.libraryDiscoveryCancel = nil
		model.libraryStatsModel.FinishDiscovery()

		return nil
	}

	// The pipeline succeeded end to end: adopt the library's maps into the shared library.
	model.library.File = message.library.File

	model.libraryStatsModel.ComputeStats()
	model.adoptCatalog(audio.BuildCatalog(model.library))

	err := audio.WriteCache(model.library.File)
	if err != nil {
		model.PushNotification("there was an error when trying to save the library to cache x_x")
	}

	model.libraryDiscoveryCancel = nil
	model.libraryStatsModel.FinishDiscovery()

	model.PushNotification(
		fmt.Sprintf("%d files have been discovered and parsed successfully", message.parsedCount),
	)

	return model.reconcileCovers()
}

// handleCoverLoadedMessage stores a resolved cover in the album cache and continues draining the visible queue.
func (model *UIModel) handleCoverLoadedMessage(message coverLoadedMessage) tea.Cmd {
	model.coverManager.FinishLoad(message.albumKey)

	albumEntry := model.libraryModel.Album(message.albumKey)
	if albumEntry == nil || !albumEntry.TrackPathsEqual(message.trackPaths) {
		return model.reconcileCovers()
	}

	if message.err != nil {
		model.coverManager.StoreCover(message.albumKey, message.trackPaths, nil)
		return model.reconcileCovers()
	}

	model.coverManager.StoreCover(message.albumKey, message.trackPaths, message.image)

	return model.reconcileCovers()
}

// handleCoverTransmittedMessage writes the encoded bitmap before applying its album's transmission record.
func (model *UIModel) handleCoverTransmittedMessage(message coverTransmittedMessage) tea.Cmd {
	isSameGeneration := message.generation == model.coverManager.Generation()

	if message.err != nil || message.raw == "" {
		if isSameGeneration {
			model.coverManager.MarkFailed(message.albumKey, message.generation)
		}
		model.coverManager.RetireTransmission(message.albumKey, message.generation)

		return model.reconcileCovers()
	}

	cellPixelWidth, cellPixelHeight := model.coverManager.CellPixelSize()
	isCellPixelValid := message.cellPixelWidth == cellPixelWidth && message.cellPixelHeight == cellPixelHeight

	albumEntry := model.libraryModel.Album(message.albumKey)
	isSameAlbum := albumEntry != nil && albumEntry.TrackPathsEqual(message.trackPaths)
	if !isSameGeneration || !isCellPixelValid || model.state != uiLibrary || !isSameAlbum ||
		!model.libraryModel.IsAlbumVisible(message.albumKey) {
		model.coverManager.RetireTransmission(message.albumKey, message.generation)
		return model.reconcileCovers()
	}

	writeBitmapCommand := tea.Raw(message.raw)
	applyResultCommand := func() tea.Msg {
		return coverAppliedMessage{
			albumKey:        message.albumKey,
			generation:      message.generation,
			imageID:         message.imageID,
			cellPixelWidth:  message.cellPixelWidth,
			cellPixelHeight: message.cellPixelHeight,
		}
	}

	return tea.Sequence(writeBitmapCommand, applyResultCommand)
}

// handleCoverAppliedMessage records the bitmap the terminal now holds.
func (model *UIModel) handleCoverAppliedMessage(message coverAppliedMessage) tea.Cmd {
	model.coverManager.FinishTransmit(message.albumKey, message.generation)

	cellPixelWidth, cellPixelHeight := model.coverManager.CellPixelSize()
	isCellPixelValid := message.cellPixelWidth == cellPixelWidth && message.cellPixelHeight == cellPixelHeight
	if message.generation != model.coverManager.Generation() || !isCellPixelValid {
		return model.reconcileCovers()
	}

	model.libraryModel.SetCoverImage(message.albumKey, message.imageID)

	return model.reconcileCovers()
}

// handleMetatagsLoadedMessage opens the metatags card once a track's tags have been read.
func (model *UIModel) handleMetatagsLoadedMessage(message metatagsLoadedMessage) tea.Cmd {
	isSameGeneration := message.generation == model.metatagsGeneration
	if !isSameGeneration || model.openOverlay != overlayNone || model.state != message.state {
		return nil
	}

	trackPath, hasTrack := model.selectedTrackPath()
	if !hasTrack || trackPath != message.trackPath {
		return nil
	}

	if message.err != nil {
		if errors.Is(message.err, context.Canceled) {
			return nil
		}

		model.PushNotification(fmt.Sprintf("could not read the metatags x_x: %v", message.err))
		return nil
	}

	model.metatagsModel.Open(message.trackPath, message.metatags)
	model.setOpenOverlay(overlayMetatags)

	return nil
}

// handleMetatagsSaveAction writes its changed properties. It stops the player if it holds the edited track.
func (model *UIModel) handleMetatagsSaveAction(trackPath string, changes audio.Metatags) tea.Cmd {
	if model.isMetatagsSaving {
		return nil
	}

	if model.libraryDiscoveryCancel != nil {
		model.PushNotification("a library scan is running, wait for it to finish before saving the metatags~")
		return nil
	}

	var stopCommand tea.Cmd
	if model.player.HoldsTrack(trackPath) {
		stopCommand = model.stopPlaybackAndScrobble(trackPath)
		model.requestAppStateSave()
	}

	model.isMetatagsSaving = true

	return tea.Batch(
		stopCommand,
		metatagsSaveCommand(model.orchestratorContext, trackPath, changes),
	)
}

// handleMetatagsSavedMessage adopts a written metatag edit into the library, cache, and playlist.
func (model *UIModel) handleMetatagsSavedMessage(message metatagsSavedMessage) tea.Cmd {
	model.isMetatagsSaving = false

	if message.err != nil {
		if errors.Is(message.err, context.Canceled) {
			return nil
		}

		model.PushNotification(fmt.Sprintf("could not save the metatags x_x: %v", message.err))
		return nil
	}

	if _, isKnownTrack := model.library.File[message.trackPath]; isKnownTrack {
		model.library.File[message.trackPath] = message.audioFile
	}

	model.playlistModel.ReplaceTrack(*message.audioFile)
	model.libraryStatsModel.ComputeStats()
	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))

	if err := audio.WriteCache(model.library.File); err != nil {
		model.PushNotification("there was an error when trying to save the library to cache x_x")
	}

	if model.openOverlay == overlayMusicBrainz && model.musicBrainzModel.TrackPath() == message.trackPath {
		// the MusicBrainz overlay goes back to the now refreshed metatags card.
		model.musicBrainzModel.Reset()
		model.metatagsModel.Open(message.trackPath, message.metatags)
		model.setOpenOverlay(overlayMetatags)
	} else if model.openOverlay == overlayMetatags && model.metatagsModel.TrackPath() == message.trackPath {
		// the card keeps showing the track it was opened for, so refresh it with the saved tags.
		model.metatagsModel.Open(message.trackPath, message.metatags)
	}

	model.PushNotification(fmt.Sprintf("saved the metatags of %s", audio.TrackTitle(message.audioFile)))

	return model.reconcileCovers()
}

// handleOpenMetatagsAction reads the track under the active view's cursor and opens its metatags card.
func (model *UIModel) handleOpenMetatagsAction() tea.Cmd {
	trackPath, hasTrack := model.selectedTrackPath()
	if !hasTrack {
		model.PushNotification("there is no track under the cursor w_w")
		return nil
	}

	model.invalidateMusicBrainzProposal()
	model.invalidateMusicBrainzMetatags()
	model.metatagsGeneration++

	return metatagsLoadCommand(model.orchestratorContext, model.metatagsGeneration, model.state, trackPath)
}

// handleMusicBrainzMetatagsAction starts a lookup for the metatags card's track.
func (model *UIModel) handleMusicBrainzMetatagsAction() tea.Cmd {
	if model.openOverlay != overlayMetatags {
		return nil
	}

	model.invalidateMusicBrainzProposal()
	model.invalidateMusicBrainzMetatags()

	return musicBrainzMetatagsStartCommand(
		model.orchestratorContext,
		model.musicBrainzMetatagsGeneration,
		model.metatagsModel.TrackPath(),
		model.musicBrainzClient,
		model.metatagsModel.Metatags(),
		model.config.Metatag.MusicBrainzMaxAttempts,
	)
}

// handleMusicBrainzMetatagsStartMessage stores the lookup's cancel func and opens the overlay in loading mode.
func (model *UIModel) handleMusicBrainzMetatagsStartMessage(message musicBrainzMetatagsStartMessage) tea.Cmd {
	if model.openOverlay != overlayMetatags {
		message.lookupCancel()
		return nil
	}
	if message.generation != model.musicBrainzMetatagsGeneration {
		message.lookupCancel()
		return nil
	}
	if model.metatagsModel.TrackPath() != message.trackPath {
		message.lookupCancel()
		return nil
	}

	model.musicBrainzMetatagsCancel = message.lookupCancel
	model.musicBrainzModel.Open(message.trackPath, message.metatags, message.progress)
	model.setOpenOverlay(overlayMusicBrainz)

	return tea.Batch(
		model.musicBrainzModel.StartSpinnerTick(),
		waitForMusicBrainzMetatagsResultCommand(message.result),
	)
}

// handleMusicBrainzMetatagsCancelAction aborts any current lookup and returns to the track's metatags view.
func (model *UIModel) handleMusicBrainzMetatagsCancelAction() tea.Cmd {
	model.invalidateMusicBrainzMetatags()
	model.musicBrainzModel.Reset()
	model.setOpenOverlay(overlayMetatags)

	return nil
}

// handleMusicBrainzMetatagsResultMessage shows the diff review or reports a failure, if any.
func (model *UIModel) handleMusicBrainzMetatagsResultMessage(message musicBrainzMetatagsResultMessage) tea.Cmd {
	if message.generation != model.musicBrainzMetatagsGeneration {
		return nil
	}
	if model.openOverlay != overlayMusicBrainz || model.musicBrainzModel.TrackPath() != message.trackPath {
		return nil
	}

	model.cancelCurrentMusicBrainzMetatags()

	if message.err != nil {
		model.handleMusicBrainzMetatagsError(message.err)
		return nil
	}

	model.showMusicBrainzMetatagsReview(message.metadata)

	return nil
}

// showMusicBrainzMetatagsReview enters review mode, notifying and returning to metatags when no changes exist.
func (model *UIModel) showMusicBrainzMetatagsReview(metadata musicbrainzapi.TrackMetadata) {
	if model.musicBrainzModel.OpenReview(metadata) != 0 {
		return
	}

	model.PushNotification("MusicBrainz proposed no metatag changes")
	model.musicBrainzModel.Reset()
	model.setOpenOverlay(overlayMetatags)
}

// handleMusicBrainzMetatagsError closes the MusicBrainz overlay and reports the lookup failure.
func (model *UIModel) handleMusicBrainzMetatagsError(err error) {
	model.musicBrainzModel.Reset()
	model.setOpenOverlay(overlayMetatags)

	if errors.Is(err, context.Canceled) {
		return
	}

	if errors.Is(err, musicbrainzapi.ErrAmbiguous) {
		model.PushNotification("TODO: more than one musicbrainz candidate")
		return
	}

	if errors.Is(err, musicbrainzapi.ErrNoMatch) {
		model.PushNotification("no MusicBrainz match found for this track x_x")
		return
	}

	if errors.Is(err, musicbrainzapi.ErrUnavailable) {
		model.PushNotification("MusicBrainz is throttling or temporarily unavailable, wait a moment and try again x_x")
		return
	}

	model.PushNotification(fmt.Sprintf("could not query MusicBrainz x_x: %v", err))
}

// startMusicBrainzProposalLookup invalidates the previous proposal and starts an automatic lookup for the new track.
func (model *UIModel) startMusicBrainzProposalLookup(trackPath string) tea.Cmd {
	model.invalidateMusicBrainzProposal()

	if !model.config.Metatag.MusicBrainzAutoLookup {
		return nil
	}

	return musicBrainzProposalStartCommand(
		model.orchestratorContext,
		model.musicBrainzProposalGeneration,
		trackPath,
		model.musicBrainzClient,
		model.config.Metatag.MusicBrainzMaxAttempts,
	)
}

// handleMusicBrainzProposalStartMessage stores the automatic lookup's cancel func and waits for its result.
func (model *UIModel) handleMusicBrainzProposalStartMessage(message musicBrainzProposalStartMessage) tea.Cmd {
	playingPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	if message.generation != model.musicBrainzProposalGeneration || !hasPlayingTrack ||
		playingPath != message.trackPath {
		message.lookupCancel()

		return nil
	}

	model.musicBrainzProposalCancel = message.lookupCancel

	return waitForMusicBrainzProposalResultCommand(message.result)
}

// handleMusicBrainzProposalResultMessage stores a changed proposal and notifies the user.
func (model *UIModel) handleMusicBrainzProposalResultMessage(message musicBrainzProposalResultMessage) tea.Cmd {
	if message.generation != model.musicBrainzProposalGeneration {
		return nil
	}

	model.cancelCurrentMusicBrainzProposal()

	playingPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	if !hasPlayingTrack || playingPath != message.trackPath {
		return nil
	}
	if message.err != nil {
		if !errors.Is(message.err, context.Canceled) {
			model.logger.Append(
				logging.LevelWarning,
				fmt.Sprintf("automatic MusicBrainz lookup failed for %s: %v", message.trackPath, message.err),
			)
		}

		return nil
	}
	proposal := musicbrainzapi.Proposal{
		TrackPath: message.trackPath,
		Metatags:  message.metatags,
		Metadata:  message.metadata,
	}
	if !proposal.HasChanges() {
		return nil
	}

	model.pendingMusicBrainzProposal = &proposal

	trackTitle := message.trackPath
	if audioFile, isKnownTrack := model.library.File[message.trackPath]; isKnownTrack {
		trackTitle = audio.TrackTitle(audioFile)
	}

	model.PushNotification(fmt.Sprintf(
		"MusicBrainz proposes changes for %s · press %s to review",
		trackTitle,
		model.keyMap.ReviewMusicBrainzProposal.Help().Key,
	))

	return nil
}

// handleReviewMusicBrainzProposalAction opens the pending proposal's review card over its metatags card.
func (model *UIModel) handleReviewMusicBrainzProposalAction() tea.Cmd {
	if model.pendingMusicBrainzProposal == nil {
		return nil
	}

	proposal := model.pendingMusicBrainzProposal
	model.pendingMusicBrainzProposal = nil

	model.metatagsModel.Open(proposal.TrackPath, proposal.Metatags)
	model.musicBrainzModel.OpenProposal(*proposal)
	model.setOpenOverlay(overlayMusicBrainz)

	return nil
}

// handlePlaylistEnqueueAction clears the playlist queue when requested, then enqueues the library's resolved target under the cursor.
func (model *UIModel) handlePlaylistEnqueueAction(target library.EnqueueTarget, clearBefore bool) tea.Cmd {
	resolution := model.resolvePlaylistEnqueueTarget(target)
	if !resolution.resolved {
		model.PushNotification(resolution.failure)
		return nil
	}

	var commands []tea.Cmd

	// beep mixes into an oto playback buffer (speakerBufferMs) that Player.Stop only suspends and never flushes, so resuming
	// for the autoplay replays up to speakerBufferMs of the old track first. beep's speaker.Clear states:
	// "previously buffered samples may still be played", and oto's Player.Reset, the only call that drops that buffer,
	// is not surfaced by beep.
	// TODO: remove this library for a CGo binding of a good audio playback.
	if clearBefore {
		if heldPath, hasHeldTrack := model.playlistModel.PlayingTrackPath(); hasHeldTrack {
			commands = append(commands, model.stopPlaybackAndScrobble(heldPath))
		}
	}

	clearedCount := 0
	if clearBefore {
		clearedCount = model.playlistModel.Clear()
	}

	queued, rejected, firstAccepted := model.playlistModel.PushBatch(resolution.candidateFiles)
	model.notifyPlaylistEnqueue(clearedCount, resolution, queued, rejected)

	if queued > 0 {
		if _, hasPlayingTrack := model.playlistModel.PlayingTrackPath(); !hasPlayingTrack {
			commands = append(commands, model.playbackToggleForResolvedTrack(firstAccepted.Path))
		}
	}

	if clearedCount > 0 || queued > 0 {
		model.requestAppStateSave()
	}

	return tea.Batch(commands...)
}

// handlePopTrackAction pops the track under the playlist queue's cursor from the queue.
func (model *UIModel) handlePopTrackAction() tea.Cmd {
	playingPath, wasPlaying := model.playlistModel.PlayingTrackPath()

	poppedAudioFile, wasPopped := model.playlistModel.PopUnderCursor()
	if !wasPopped {
		return nil
	}

	var scrobbleCmd tea.Cmd
	if wasPlaying && poppedAudioFile.Path == playingPath {
		scrobbleCmd = model.stopPlaybackAndScrobble(playingPath)
	}

	model.PushNotification(fmt.Sprintf("popped %s", audio.TrackTitle(&poppedAudioFile)))
	model.requestAppStateSave()

	return scrobbleCmd
}

// handleClearPlaylistAction empties the playlist queue, stopping playback if it's currently active.
func (model *UIModel) handleClearPlaylistAction() tea.Cmd {
	playingPath, wasPlaying := model.playlistModel.PlayingTrackPath()

	removedCount := model.playlistModel.Clear()
	if removedCount == 0 {
		model.PushNotification("the queue is already empty w_w")
		return nil
	}

	var scrobbleCmd tea.Cmd
	if wasPlaying {
		scrobbleCmd = model.stopPlaybackAndScrobble(playingPath)
	}

	model.PushNotification(fmt.Sprintf("cleared %d %s from the queue", removedCount, trackCountNoun(removedCount)))
	model.requestAppStateSave()

	return scrobbleCmd
}

// handlePlayOrPauseAction resolves the playlist's current track and hands the actual playback call to playbackToggleCommand.
func (model *UIModel) handlePlayOrPauseAction() tea.Cmd {
	trackPath, hasTrack := model.playlistModel.SelectedTrackPath()
	if !hasTrack {
		trackPath, hasTrack = model.playlistModel.FirstTrackPath()
		if !hasTrack {
			model.PushNotification("the queue is empty, nothing to play w_w")
			return nil
		}
	}

	return model.playbackToggleForResolvedTrack(trackPath)
}

// handlePlayPauseLoadedAction plays the playlist's loaded track, or toggles its pause when the player already holds it.
func (model *UIModel) handlePlayPauseLoadedAction() tea.Cmd {
	trackPath, hasTrack := model.playlistModel.PlayingTrackPath()
	if !hasTrack {
		trackPath, hasTrack = model.playlistModel.FirstTrackPath()
		if !hasTrack {
			model.PushNotification("the queue is empty, nothing to play w_w")
			return nil
		}
	}

	return model.playbackToggleForResolvedTrack(trackPath)
}

// handlePlaybackResultMessage surfaces the play or pause result as a notification.
func (model *UIModel) handlePlaybackResultMessage(message playbackResultMessage) tea.Cmd {
	if errors.Is(message.err, audio.ErrBusy) {
		return nil
	}

	if message.err != nil {
		model.PushNotification(fmt.Sprintf("playback did not respond x_x: %v", message.err))

		if model.player.HasTrack() {
			return nil
		}

		model.setPlaybackToIdle()
		model.requestAppStateSave()

		return nil
	}

	if !message.isNextTrack {
		model.playlistModel.SetPlayingTrack(message.filePath)
	}

	if message.isPaused {
		model.footerModel.SetMode(footer.ModePaused)
		model.syncProgressBar()
		model.playbackProgressGeneration++
		model.PushNotification(fmt.Sprintf("paused %s", message.trackTitle))
		model.requestAppStateSave()

		return nil
	}

	model.footerModel.SetMode(footer.ModePlaying)
	model.footerModel.SetTrackTitle(message.trackTitle)
	model.syncProgressBar()

	// a new play owns a fresh tick chain, invalidating any chain left over from the previous track.
	model.playbackProgressGeneration++
	progressCommand := playbackProgressTickCommand(model.playbackProgressGeneration)

	// only pushes the notification of a play when the user triggered the action manually.
	if !message.isNextTrack {
		model.PushNotification(fmt.Sprintf("playing %s", message.trackTitle))
	}

	scrobbleCmd := model.scrobbleStartCommand(
		message.filePath,
		playedSecondsToDuration(message.displacedPlayedSeconds),
	)

	var proposalCmd tea.Cmd
	if !message.isResume {
		proposalCmd = model.startMusicBrainzProposalLookup(message.filePath)
	}

	model.requestAppStateSave()

	return tea.Batch(progressCommand, model.announceNowPlaying(message.filePath), scrobbleCmd, proposalCmd)
}

// handlePlaybackProgressTickMessage refreshes the progress bar from the player.
func (model *UIModel) handlePlaybackProgressTickMessage(message playbackProgressTickMessage) tea.Cmd {
	if message.generation != model.playbackProgressGeneration {
		return nil
	}

	model.syncProgressBar()

	return playbackProgressTickCommand(message.generation)
}

// syncProgressBar reads the player's progress and pushes it into the progress bar.
func (model *UIModel) syncProgressBar() {
	elapsed, total := model.player.Progress()
	model.progressBarModel.SetProgress(elapsed, total)
}

// resetProgressBar drops the progress bar to zero and invalidates its tick chain.
func (model *UIModel) resetProgressBar() {
	model.progressBarModel.Reset()
	model.playbackProgressGeneration++
}

// setPlaybackToIdle drops the footer, progress bar, and queue highlight to idle.
func (model *UIModel) setPlaybackToIdle() {
	model.invalidateMusicBrainzProposal()

	model.footerModel.SetMode(footer.ModeIdle)
	model.footerModel.SetTrackTitle("")

	model.resetProgressBar()
	model.playlistModel.ClearPlayingTrack()
}

// announceNowPlaying sends the last.fm now-playing notification for a confirmed, non-paused play.
func (model *UIModel) announceNowPlaying(filePath string) tea.Cmd {
	if !model.scrobbleClient.IsAuthenticated() {
		return nil
	}

	audioFile, isKnownTrack := model.library.File[filePath]
	if !isKnownTrack || audioFile.Artist == "" || audioFile.Title == "" {
		return nil
	}

	return nowPlayingCommand(model.orchestratorContext, model.scrobbleClient, scrobble.NowPlayingTrack{
		Artist:      audioFile.Artist,
		Title:       audioFile.Title,
		Album:       audioFile.Album,
		TrackNumber: audioFile.Track,
		Duration:    audioFile.Length,
	})
}

// scrobbleStartCommand arms the tracker on a newly started play and returns the displaced play's scrobble command.
func (model *UIModel) scrobbleStartCommand(filePath string, played time.Duration) tea.Cmd {
	if !model.scrobbleClient.IsAuthenticated() {
		model.scrobbleTracker.Reset()
		return nil
	}

	return model.scrobbleCommandFor(model.scrobbleTracker.Start(
		filePath,
		model.scrobbleTrackFor(filePath),
		played,
		time.Now(),
	))
}

// scrobbleStopCommand consumes the timed play on its listened time, for a track the user stopped before it ended.
func (model *UIModel) scrobbleStopCommand(played time.Duration) tea.Cmd {
	if !model.scrobbleClient.IsAuthenticated() {
		model.scrobbleTracker.Reset()
		return nil
	}

	return model.scrobbleCommandFor(model.scrobbleTracker.Stop(played))
}

// scrobbleEndCommand consumes the timed play on its own full duration, for a track that reached its natural end.
func (model *UIModel) scrobbleEndCommand() tea.Cmd {
	if !model.scrobbleClient.IsAuthenticated() {
		model.scrobbleTracker.Reset()
		return nil
	}

	return model.scrobbleCommandFor(model.scrobbleTracker.End())
}

// scrobbleCommandFor wraps a consumed play into its last.fm command, nil when the client decided nothing is to scrobble.
func (model *UIModel) scrobbleCommandFor(track scrobble.ScrobbleTrack, shouldScrobble bool) tea.Cmd {
	if !shouldScrobble {
		return nil
	}

	return scrobbleCommand(model.orchestratorContext, model.scrobbleClient, track)
}

// scrobbleTrackFor maps a known, tagged library track to its scrobble payload.
func (model *UIModel) scrobbleTrackFor(filePath string) scrobble.ScrobbleTrack {
	audioFile, isKnownTrack := model.library.File[filePath]
	if !isKnownTrack || audioFile.Artist == "" || audioFile.Title == "" {
		return scrobble.ScrobbleTrack{}
	}

	return scrobble.ScrobbleTrack{
		Artist:      audioFile.Artist,
		Title:       audioFile.Title,
		Album:       audioFile.Album,
		TrackNumber: audioFile.Track,
		Duration:    audioFile.Length,
	}
}

// handleTrackEndedMessage advances to the track after the finished one under the queue's play and repeat modes.
func (model *UIModel) handleTrackEndedMessage(message trackEndedMessage) tea.Cmd {
	playedPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	if !hasPlayingTrack {
		model.setPlaybackToIdle()
		return nil
	}
	if message.trackPath != playedPath {
		return nil
	}

	model.resetProgressBar()
	model.invalidateMusicBrainzProposal()

	// as the track ended, it gets scrobbled automatically before deciding/playing the next one.
	scrobbleCmd := model.scrobbleEndCommand()

	nextTrack, hasTrack := model.advanceToPlayableTrack()
	if !hasTrack {
		model.setPlaybackToIdle()
		model.requestAppStateSave()

		return scrobbleCmd
	}

	if playerError := model.player.Err(); playerError != nil {
		model.PushNotification(fmt.Sprintf("playback is unavailable x_x: %v", playerError))
		model.setPlaybackToIdle()
		model.requestAppStateSave()

		return scrobbleCmd
	}

	model.requestAppStateSave()

	return tea.Batch(
		scrobbleCmd,
		playbackToggleCommand(model.player, nextTrack.Path, audio.TrackTitle(&nextTrack), true),
	)
}

// advanceToPlayableTrack advances the queue past tracks that have no decoder.
func (model *UIModel) advanceToPlayableTrack() (audio.AudioFile, bool) {
	queueLength := model.playlistModel.QueueLength()
	for range queueLength {
		nextTrack, hasTrack := model.playlistModel.AdvancePlayingTrack()
		if !hasTrack {
			return audio.AudioFile{}, false
		}
		if audio.IsTrackFormatSupported(nextTrack.Path) {
			return nextTrack, true
		}

		model.PushNotification(fmt.Sprintf("skipping %s, unsupported format", audio.TrackTitle(&nextTrack)))
	}

	return audio.AudioFile{}, false
}

// handleVolumeUpAction increases the playback volume and reports it on the footer's volume item.
func (model *UIModel) handleVolumeUpAction() tea.Cmd {
	volumeResult := model.player.Volume()
	if volumeResult == 100 {
		return nil
	}

	if volumeResult < 10 {
		volumeResult += 1
	} else {
		volumeResult += volumeStepPercent
	}

	model.player.SetVolume(volumeResult)
	model.footerModel.SetVolume(volumeResult)
	model.requestAppStateSave()

	return nil
}

// handleVolumeDownAction decreases the playback volume and reports it on the footer's volume item.
func (model *UIModel) handleVolumeDownAction() tea.Cmd {
	volumeResult := model.player.Volume()
	if volumeResult == 0 {
		return nil
	}

	if volumeResult <= 10 {
		volumeResult -= 1
	} else {
		volumeResult -= volumeStepPercent
	}

	model.player.SetVolume(volumeResult)
	model.footerModel.SetVolume(volumeResult)
	model.requestAppStateSave()

	return nil
}

// handleToggleVolumeMuteAction mutes or unmutes the playback, reports it on the footer's volume item, and notifies.
func (model *UIModel) handleToggleVolumeMuteAction() tea.Cmd {
	volume := model.player.ToggleMute()
	model.footerModel.SetVolume(volume)

	if volume == 0 {
		model.PushNotification("volume muted")
	} else {
		model.PushNotification(fmt.Sprintf("volume unmuted at %d%%", volume))
	}

	model.requestAppStateSave()

	return nil
}

// handleLastfmAuthGetTokenStartMessage stores the auth's cancel func, marks the client as authenticating, and starts both
// the spinner frame chain and the result waiter.
func (model *UIModel) handleLastfmAuthGetTokenStartMessage(message lastfmGetTokenStartMessage) tea.Cmd {
	if message.generation != model.scrobbleAuthGeneration {
		message.authCancel()
		return nil
	}

	model.PushNotification("starting authentication with last.fm...")

	model.scrobbleClientAuthCancel = message.authCancel
	model.scrobbleClient.SetAuthenticatingStatus(true)

	return tea.Batch(model.lastfmModel.StartSpinnerTick(), waitForLastfmGetTokenResultCommand(message.result))
}

// handleLastfmAuthGetTokenResultMessage starts the session poll once the token is obtained. The authorization URL is
// copied to the clipboard and opened in the browser so the user can grant access, then the session poll waits for it.
func (model *UIModel) handleLastfmAuthGetTokenResultMessage(message lastfmGetTokenResultMessage) tea.Cmd {
	if message.generation != model.scrobbleAuthGeneration {
		return nil
	}

	if message.err != nil {
		model.scrobbleClientAuthCancel = nil
		model.scrobbleClient.SetAuthenticatingStatus(false)

		if errors.Is(message.err, context.Canceled) {
			return nil
		}

		if errors.Is(message.err, context.DeadlineExceeded) {
			model.PushNotification("last.fm authentication timed out, please try again x_x")
			return nil
		}

		model.PushNotification(fmt.Sprintf("error when authenticating: %s", message.err))
		return nil
	}

	authorizeURL := model.scrobbleClient.AuthorizeURL(message.token)
	model.PushNotification("auth url copied to your clipboard~")

	return tea.Batch(
		tea.SetClipboard(authorizeURL),
		browserOpenCommand(authorizeURL),
		lastfmGetSessionStartCommand(
			model.orchestratorContext,
			message.generation,
			model.scrobbleClient,
			message.token,
		),
	)
}

// handleLastfmAuthGetSessionStartMessage stores the session poll's cancel func so abort/quit can stop it, then starts the
// result waiter.
func (model *UIModel) handleLastfmAuthGetSessionStartMessage(message lastfmGetSessionStartMessage) tea.Cmd {
	if message.generation != model.scrobbleAuthGeneration {
		message.authCancel()
		return nil
	}

	model.scrobbleClientAuthCancel = message.authCancel
	return waitForLastfmGetSessionResultCommand(message.result)
}

// handleLastfmAuthGetSessionResultMessage finalizes the last.fm authentication routine, committing the session on success
// and persisting the session key and account username into the vault.
func (model *UIModel) handleLastfmAuthGetSessionResultMessage(message lastfmGetSessionResultMessage) tea.Cmd {
	if message.generation != model.scrobbleAuthGeneration {
		return nil
	}

	model.scrobbleClientAuthCancel = nil
	model.scrobbleClient.SetAuthenticatingStatus(false)

	if message.err != nil {
		if errors.Is(message.err, context.Canceled) {
			return nil
		}

		if errors.Is(message.err, context.DeadlineExceeded) {
			model.PushNotification("last.fm authentication timed out, please try again~")
			return nil
		}

		model.PushNotification(fmt.Sprintf("error when authenticating: %s", message.err))
		return nil
	}

	model.scrobbleClient.SetSession(message.sessionKey, message.username)
	model.PushNotification(fmt.Sprintf("welcome %s~", message.username))

	if !model.vaultStore.State().IsOperational() {
		model.PushNotification("last.fm session will not be saved as the secret storage is unavailable >.>")
		return nil
	}

	return lastfmStoreSessionCommand(model.vaultStore, message.sessionKey, message.username)
}

// handleNowPlayingResultMessage surfaces a now-playing notification when the last.fm API rejected with an invalid session key.
func (model *UIModel) handleNowPlayingResultMessage(message nowPlayingResultMessage) tea.Cmd {
	model.notifyInvalidLastfmSession(message.err)
	return nil
}

// handleScrobbleResultMessage surfaces a scrobble notification when the last.fm API rejected with an invalid session key.
func (model *UIModel) handleScrobbleResultMessage(message scrobbleResultMessage) tea.Cmd {
	model.notifyInvalidLastfmSession(message.err)
	return nil
}

// notifyInvalidLastfmSession asks the user to reauthenticate when a last.fm write was rejected with an invalid session key.
func (model *UIModel) notifyInvalidLastfmSession(err error) {
	if errors.Is(err, scrobble.ErrInvalidSessionKey) {
		model.PushNotification("last.fm rejected the session key, please authenticate again x_x")
	}
}

// handleVaultProbeResultMessage reacts to the secret store probe settling.
func (model *UIModel) handleVaultProbeResultMessage(message vaultProbeResultMessage) tea.Cmd {
	if message.err != nil {
		model.logger.Append(
			logging.LevelWarning,
			fmt.Sprintf("secret storage is unavailable, the last.fm session will not be saved: %s", message.err),
		)

		return nil
	}

	return vaultLoadSessionCommand(model.vaultStore)
}

// handleVaultSessionLoadResultMessage restores the stored last.fm session, if any.
func (model *UIModel) handleVaultSessionLoadResultMessage(message vaultSessionLoadResultMessage) tea.Cmd {
	if message.sessionKey == "" {
		return nil
	}

	model.scrobbleClient.SetSession(message.sessionKey, message.username)
	model.PushNotification(fmt.Sprintf("welcome back, %s~", message.username))

	return nil
}

// handleVaultWriteResultMessage surfaces a failed last.fm vault write or delete as a notification.
func (model *UIModel) handleVaultWriteResultMessage(message vaultWriteResultMessage) tea.Cmd {
	if message.err != nil {
		model.PushNotification(fmt.Sprintf("could not %s: %s", message.operation, message.err))
	}

	return nil
}

// handleLastfmAuthAbortGetTokenAction aborts the ongoing authentication process.
func (model *UIModel) handleLastfmAuthAbortGetTokenAction() tea.Cmd {
	if !model.scrobbleClient.IsAuthenticating() {
		model.PushNotification("you are not authenticating with last.fm! e_e")
		return nil
	}

	model.cancelCurrentLastfmAuthentication()
	model.scrobbleAuthGeneration++
	model.scrobbleClient.SetAuthenticatingStatus(false)
	model.PushNotification("abort login~")

	return nil
}

// handleLastfmAuthClearSessionAction clears the currently saved last.fm auth session, if any, and removes the session key
// and username from the vault.
func (model *UIModel) handleLastfmAuthClearSessionAction() tea.Cmd {
	if !model.scrobbleClient.IsAuthenticated() {
		model.PushNotification("you are not authenticated with last.fm! e_e")
		return nil
	}

	model.scrobbleClient.ClearSession()
	model.scrobbleTracker.Reset()
	model.PushNotification("clear session~")

	if !model.vaultStore.State().IsOperational() {
		return nil
	}

	return lastfmClearSessionCommand(model.vaultStore)
}
