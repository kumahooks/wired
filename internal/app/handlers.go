package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"wired/internal/app/components/footer"
	"wired/internal/app/components/initializing"
	"wired/internal/app/components/library"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/theme"
)

// showInitializationScreen flips the UI from the silent bootstrapping state to the initialization screen.
func (model *UIModel) showInitializationScreen() {
	if model.state == uiBootstrapping {
		model.setState(uiInitializing)
	}
}

// handleConfigLoadedMessage processes a configLoadedMessage. Feedback and failure branch on the origin: initialization
// logs into its screen buffer and chains the library cache load, while user actions push notifications only.
func (model *UIModel) handleConfigLoadedMessage(message configLoadedMessage) tea.Cmd {
	// feedback branches a notification log on the type of `message.origin`.
	var feedback func(string, initializing.LogType)

	if message.origin == configLoadOriginInit {
		feedback = func(text string, level initializing.LogType) {
			model.initializationModel.AppendLog(text, level)
		}
	} else {
		feedback = func(text string, level initializing.LogType) {
			switch level {
			case initializing.LogError, initializing.LogWarning:
				model.PushNotification(text)
			}
		}
	}

	if message.err != nil {
		feedback(message.err.Error(), initializing.LogError)

		if message.origin == configLoadOriginInit {
			model.showInitializationScreen()
			model.initializationModel.SetConfigError()
		}

		return nil
	}

	if message.isConfigDefaults {
		feedback("no config file found, loading one using defaults~", initializing.LogNormal)
	}

	// Publish the loaded config through the shared pointer so the orchestrator and the UI see the same values.
	*model.config = *message.config
	model.libraryStatsModel.SetLibraryPaths(model.config.LibrariesPaths)
	model.footerModel.SetAppName(model.config.Title)
	feedback("config loaded successfully~", initializing.LogNormal)

	// Load and apply the config's loaded theme.
	feedback("loading themes...", initializing.LogNormal)
	model.theme = theme.New(model.config.Theme)
	model.applyThemeToComponents()
	feedback("theme loaded successfully~", initializing.LogNormal)

	// Parse and apply the config's loaded keybinds.
	feedback("resolving keybindings...", initializing.LogNormal)
	resolvedKeyMap, keymapErr := keymap.New(model.config.Keybinds)
	if keymapErr != nil {
		return model.handleConfigLoadedKeymapError(message.origin, feedback, keymapErr)
	}
	model.keyMap = resolvedKeyMap
	model.applyKeyMapToComponents()
	feedback("keybindings loaded successfully~", initializing.LogNormal)

	// If the user has any invalid path in its config, report it.
	if len(message.invalidLibraryPaths) > 0 {
		pluralSuffix := ""
		if len(message.invalidLibraryPaths) > 1 {
			pluralSuffix = "s"
		}

		feedback(
			fmt.Sprintf(
				"invalid path%s found (╥﹏╥): %s",
				pluralSuffix,
				strings.Join(message.invalidLibraryPaths, ", "),
			),
			initializing.LogWarning,
		)
	}

	// Only the initialization pipeline continues into the library cache load.
	if message.origin == configLoadOriginInit {
		return initializationLoadLibraryCacheCommand()
	}

	// For a user config reload push notification for the success.
	model.PushNotification("config loaded successfully~")

	return nil
}

// applyThemeToComponents rebuilds every component's style from the UIModel's current theme.
func (model *UIModel) applyThemeToComponents() {
	model.initializationModel.ApplyTheme(model.theme)
	model.libraryStatsModel.ApplyTheme(model.theme)
	model.libraryModel.ApplyTheme(model.theme)
	model.playlistModel.ApplyTheme(model.theme)
	model.whichkeyModel.ApplyTheme(model.theme)
	model.notificationModel.ApplyTheme(model.theme)
	model.dialogModel.ApplyTheme(model.theme)
	model.footerModel.ApplyTheme(model.theme)
}

// handleConfigLoadedKeymapError handles keymap.New failing during a config load. Initialization logs the failure and
// marks a config error for the user to fix. In an error scenarioo, the previously resolved keymap is kept in both cases.
func (model *UIModel) handleConfigLoadedKeymapError(
	origin configLoadOrigin,
	feedback func(string, initializing.LogType),
	keymapErr error,
) tea.Cmd {
	if origin == configLoadOriginInit {
		model.showInitializationScreen()

		feedback(keymapErr.Error(), initializing.LogError)
		feedback("keybindings failed to load, fallbacking to previous bindings x_x", initializing.LogError)

		model.initializationModel.SetConfigError()
		return nil
	}

	feedback(fmt.Sprintf("keybindings failed to load: %s", keymapErr.Error()), initializing.LogError)
	feedback("keeping previous keybindings x_x", initializing.LogError)

	return nil
}

// applyKeyMapToComponents pushes the UIModel's current keymap to every component that renders or matches keys.
func (model *UIModel) applyKeyMapToComponents() {
	model.initializationModel.ApplyKeyMap(model.keyMap)
	model.libraryStatsModel.ApplyKeyMap(model.keyMap)
	model.libraryModel.ApplyKeyMap(model.keyMap)
	model.playlistModel.ApplyKeyMap(model.keyMap)
	model.dialogModel.ApplyKeyMap(model.keyMap)
	model.whichkeyModel.SetBindings(model.commandBindingsFor(model.state))
	model.whichkeyModel.ApplyCloseKeybinding(model.keyMap.GoBack)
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
		model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))

		model.setState(uiLibrary)
		return nil
	}

	// without any cache, show to the user warnings/errors if any, and let them proceed if willing.
	if len(model.config.LibrariesPaths) > 0 {
		model.initializationModel.AppendLog(
			"no songs found, you might want to discover them later~",
			initializing.LogWarning,
		)
	} else {
		model.initializationModel.AppendLog("no library paths found ;_;", initializing.LogError)
		model.initializationModel.SetConfigError()
	}

	model.showInitializationScreen()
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
	model.libraryModel.SetCatalog(audio.BuildCatalog(model.library))

	err := audio.WriteCache(model.library.File)
	if err != nil {
		model.PushNotification("there was an error when trying to save the library to cache x_x")
	}

	model.libraryDiscoveryCancel = nil
	model.libraryStatsModel.FinishDiscovery()

	model.PushNotification(
		fmt.Sprintf("%d files have been discovered and parsed successfully", message.parsedCount),
	)

	return nil
}

// enqueueTargetResolution carries what one enqueue attempt found before the playlist is touched.
type enqueueTargetResolution struct {
	subject        string            // subject is the display name the copy addresses (a title, an album, an artist).
	candidateFiles []audio.AudioFile // candidateFiles are the value-copied candidates to append.
	failure        string            // failure is the failure copy, set when the attempt resolved to nothing.
	resolved       bool              // resolved reports whether the target named anything, whether queue-able or not.
}

// handleEnqueueAction clears the playlist queue when requested, then enqueues the library's resolved target under the cursor.
func (model *UIModel) handleEnqueueAction(target library.EnqueueTarget, clearBefore bool) tea.Cmd {
	resolution := model.resolveEnqueueTarget(target)
	if !resolution.resolved {
		model.PushNotification(resolution.failure)
		return nil
	}

	clearedCount := 0
	if clearBefore {
		clearedCount = model.playlistModel.Clear()
	}

	queued, rejected, firstAccepted := model.playlistModel.PushBatch(resolution.candidateFiles)
	model.pushEnqueueNotification(clearedCount, resolution, queued, rejected)

	if queued > 0 {
		if _, hasPlayingTrack := model.playlistModel.PlayingTrackPath(); !hasPlayingTrack {
			return model.playbackToggleForResolvedTrack(firstAccepted.Path)
		}
	}

	return nil
}

// pushEnqueueNotification reports one enqueue attempt.
func (model *UIModel) pushEnqueueNotification(
	clearedCount int,
	resolution enqueueTargetResolution,
	queued int,
	rejected int,
) {
	if clearedCount == 0 {
		switch {
		case len(resolution.candidateFiles) == 1 && queued == 0:
			model.PushNotification(fmt.Sprintf("%s is already in the queue", resolution.subject))
		case len(resolution.candidateFiles) > 1 && queued == 0:
			model.PushNotification(fmt.Sprintf("every track from %s is already in the queue", resolution.subject))
		case len(resolution.candidateFiles) > 1 && rejected > 0:
			model.PushNotification(
				fmt.Sprintf(
					"queued %d %s from %s, %d %s already in the queue",
					queued,
					trackCountNoun(queued),
					resolution.subject,
					rejected,
					trackCountNoun(rejected),
				),
			)
		case len(resolution.candidateFiles) > 1:
			model.PushNotification(
				fmt.Sprintf("queued %d %s from %s", queued, trackCountNoun(queued), resolution.subject),
			)
		case queued == 1:
			model.PushNotification(fmt.Sprintf("queued %s", resolution.subject))
		default:
			model.PushNotification("there is nothing under the cursor to enqueue w_w")
		}

		return
	}

	model.PushNotification(
		fmt.Sprintf(
			"cleared %d %s and queued %d %s from %s",
			clearedCount,
			trackCountNoun(clearedCount),
			len(resolution.candidateFiles),
			trackCountNoun(len(resolution.candidateFiles)),
			resolution.subject,
		),
	)
}

// resolveEnqueueTarget resolves the library's enqueue target by its kind.
func (model *UIModel) resolveEnqueueTarget(target library.EnqueueTarget) enqueueTargetResolution {
	switch target.Kind {
	case library.EnqueueArtist:
		return model.resolveEnqueueArtist(target.Value)
	case library.EnqueueAlbum:
		return model.resolveEnqueueAlbum(target.Value)
	default:
		return model.resolveEnqueueTrack(target.Value)
	}
}

// resolveEnqueueArtist resolves the artist addressed by the given key into its whole catalog, in album order.
func (model *UIModel) resolveEnqueueArtist(artistKey string) enqueueTargetResolution {
	artistEntry := model.findCatalogArtist(artistKey)
	if artistEntry == nil {
		return enqueueTargetResolution{failure: "the artist under the cursor is not in the library w_w"}
	}

	var candidateFiles []audio.AudioFile
	for _, albumEntry := range artistEntry.Albums {
		for _, audioFile := range albumEntry.Files {
			candidateFiles = append(candidateFiles, *audioFile)
		}
	}

	if len(candidateFiles) == 0 {
		return enqueueTargetResolution{failure: fmt.Sprintf("%s has no tracks to queue", artistEntry.Name)}
	}

	return enqueueTargetResolution{subject: artistEntry.Name, candidateFiles: candidateFiles, resolved: true}
}

// resolveEnqueueAlbum resolves the album addressed by the given key into its whole track list.
func (model *UIModel) resolveEnqueueAlbum(albumKey string) enqueueTargetResolution {
	albumEntry := model.findCatalogAlbum(albumKey)
	if albumEntry == nil {
		return enqueueTargetResolution{failure: "the album under the cursor is not in the library w_w"}
	}

	if len(albumEntry.Files) == 0 {
		return enqueueTargetResolution{failure: fmt.Sprintf("%s has no tracks to queue", albumEntry.Name)}
	}

	candidateFiles := make([]audio.AudioFile, 0, len(albumEntry.Files))
	for _, audioFile := range albumEntry.Files {
		candidateFiles = append(candidateFiles, *audioFile)
	}

	return enqueueTargetResolution{subject: albumEntry.Name, candidateFiles: candidateFiles, resolved: true}
}

// resolveEnqueueTrack resolves the track at the given path into its single value copy.
func (model *UIModel) resolveEnqueueTrack(filePath string) enqueueTargetResolution {
	audioFile, isKnownTrack := model.library.File[filePath]
	if !isKnownTrack {
		return enqueueTargetResolution{failure: "the track under the cursor is not in the library w_w"}
	}

	return enqueueTargetResolution{
		subject:        audio.TrackTitle(audioFile),
		candidateFiles: []audio.AudioFile{*audioFile},
		resolved:       true,
	}
}

// handlePopTrackAction pops the track under the playlist queue's cursor from the queue.
func (model *UIModel) handlePopTrackAction() tea.Cmd {
	playingPath, wasPlaying := model.playlistModel.PlayingTrackPath()

	poppedAudioFile, wasPopped := model.playlistModel.PopUnderCursor()
	if !wasPopped {
		return nil
	}

	if wasPlaying && poppedAudioFile.Path == playingPath {
		model.stopPlaybackOf(playingPath)
	}

	model.PushNotification(fmt.Sprintf("popped %s", audio.TrackTitle(&poppedAudioFile)))

	return nil
}

// handleClearPlaylistAction empties the playlist queue, stopping playback if it's currently active.
func (model *UIModel) handleClearPlaylistAction() tea.Cmd {
	playingPath, wasPlaying := model.playlistModel.PlayingTrackPath()

	removedCount := model.playlistModel.Clear()
	if removedCount == 0 {
		model.PushNotification("the queue is already empty w_w")
		return nil
	}

	if wasPlaying {
		model.stopPlaybackOf(playingPath)
	}

	model.PushNotification(fmt.Sprintf("cleared %d %s from the queue", removedCount, trackCountNoun(removedCount)))

	return nil
}

// stopPlaybackOf stops the player when it holds the given track and resets the footer to idle.
func (model *UIModel) stopPlaybackOf(trackPath string) {
	if trackPath == "" {
		return
	}

	model.player.Stop()
	model.playlistModel.SetPlayingTrack("")
	model.footerModel.SetMode(footer.ModeIdle)
	model.footerModel.SetTrackTitle("")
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

// playbackToggleForResolvedTrack resolves the audio file of a track path and hands the playback call to playbackToggleCommand.
func (model *UIModel) playbackToggleForResolvedTrack(trackPath string) tea.Cmd {
	audioFile, isKnownTrack := model.library.File[trackPath]
	if !isKnownTrack {
		model.PushNotification("the selected track is not in the library w_w")
		return nil
	}

	if playerError := model.player.Err(); playerError != nil {
		model.PushNotification(fmt.Sprintf("playback is unavailable x_x: %v", playerError))
		return nil
	}

	return playbackToggleCommand(model.player, trackPath, audio.TrackTitle(audioFile), false)
}

// handlePlaybackResultMessage surfaces the play or pause result as a notification.
func (model *UIModel) handlePlaybackResultMessage(message playbackResultMessage) tea.Cmd {
	if errors.Is(message.err, audio.ErrBusy) {
		return nil
	}

	if message.err != nil {
		model.PushNotification(fmt.Sprintf("playback did not respond x_x: %v", message.err))
		model.footerModel.SetMode(footer.ModeIdle)

		return nil
	}

	if !message.isNextTrack {
		model.playlistModel.SetPlayingTrack(message.filePath)
	}

	if message.isPaused {
		model.footerModel.SetMode(footer.ModePaused)
		model.PushNotification(fmt.Sprintf("paused %s", message.trackTitle))
	} else {
		model.footerModel.SetMode(footer.ModePlaying)
		model.footerModel.SetTrackTitle(message.trackTitle)

		// only notify play when the user triggered the action manually.
		if !message.isNextTrack {
			model.PushNotification(fmt.Sprintf("playing %s", message.trackTitle))
		}
	}

	return nil
}

// handleTrackEndedMessage advances to the track after the finished one under the queue's play and repeat modes.
func (model *UIModel) handleTrackEndedMessage(message trackEndedMessage) tea.Cmd {
	playedPath, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	if !hasPlayingTrack {
		model.footerModel.SetMode(footer.ModeIdle)
		model.footerModel.SetTrackTitle("")

		return nil
	}
	if message.trackPath != playedPath {
		return nil
	}

	nextTrack, hasTrack := model.playlistModel.AdvancePlayingTrack()
	if !hasTrack {
		model.footerModel.SetMode(footer.ModeIdle)
		model.footerModel.SetTrackTitle("")

		return nil
	}

	if playerError := model.player.Err(); playerError != nil {
		model.PushNotification(fmt.Sprintf("playback is unavailable x_x: %v", playerError))

		return nil
	}

	return playbackToggleCommand(model.player, nextTrack.Path, audio.TrackTitle(&nextTrack), true)
}

// handleVolumeUpAction increases the playback volume and reports it on the footer's volume item.
func (model *UIModel) handleVolumeUpAction() tea.Cmd {
	model.player.SetVolume(model.player.Volume() + volumeStepPercent)
	model.footerModel.SetVolume(model.player.Volume())

	return nil
}

// handleVolumeDownAction decreases the playback volume and reports it on the footer's volume item.
func (model *UIModel) handleVolumeDownAction() tea.Cmd {
	model.player.SetVolume(model.player.Volume() - volumeStepPercent)
	model.footerModel.SetVolume(model.player.Volume())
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

	return nil
}

// findCatalogAlbum returns the catalog's album entry with the given key, or nil.
// TODO: this is O(n), in case this doesn't scale well, it's better to design this either against a map or use the fact
// the albums are sorted by name and do a binary search.
func (model *UIModel) findCatalogAlbum(albumKey string) *audio.AlbumEntry {
	for _, albumEntry := range model.libraryModel.Catalog().Albums {
		if albumEntry.Key == albumKey {
			return albumEntry
		}
	}

	return nil
}

// findCatalogArtist returns the catalog's artist entry with the given key, or nil.
// TODO: this is O(n), in case this doesn't scale well, it's better to design this either against a map or use the fact
// the artists are sorted by name and do a binary search.
func (model *UIModel) findCatalogArtist(artistKey string) *audio.ArtistEntry {
	for _, artistEntry := range model.libraryModel.Catalog().Artists {
		if artistEntry.Key == artistKey {
			return artistEntry
		}
	}

	return nil
}

// trackCountNoun returns the noun for a track count, singular or plural.
func trackCountNoun(count int) string {
	if count == 1 {
		return "track"
	}

	return "tracks"
}
