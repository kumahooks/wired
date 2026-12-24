package ui

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	tea "charm.land/bubbletea/v2"

	"wired/internal/app/components/notification"
	"wired/internal/core/appstate"
	"wired/internal/core/audio"
	"wired/internal/core/config"
	"wired/internal/core/cover"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/scrobble"
	"wired/internal/core/terminal"
	"wired/internal/core/vault"
)

// terminalFeaturesQueryCommand returns a tea.Cmd that asks the terminal for its rendering features.
func terminalFeaturesQueryCommand() tea.Cmd {
	return tea.Raw(terminal.QuerySequence())
}

// terminalSizeQueryCommand returns a tea.Cmd that asks the terminal for its text-area pixel size and cell size.
func terminalSizeQueryCommand() tea.Cmd {
	return tea.Raw(terminal.SizeQuerySequence())
}

// configLoadCommand returns a tea.Cmd that loads config from disk into a fresh *Config. The origin tag travels with the
// result so the handler can decide whether the startup pipeline continues and whether to push notifications.
func configLoadCommand(origin configLoadOrigin) tea.Cmd {
	return func() tea.Msg {
		loadedConfig, isConfigDefaults, invalidLibraryPaths, err := config.Load()

		return configLoadedMessage{
			config:              loadedConfig,
			isConfigDefaults:    isConfigDefaults,
			invalidLibraryPaths: invalidLibraryPaths,
			err:                 err,
			origin:              origin,
		}
	}
}

// configSaveCommand returns a tea.Cmd that persists the given config value.
func configSaveCommand(configValue config.Config) tea.Cmd {
	return func() tea.Msg {
		return configSaveResultMessage{
			err: configValue.Save(),
		}
	}
}

// vaultProbeCommand returns a tea.Cmd that probes the secret store off the startup path, reporting whether it answers.
func vaultProbeCommand(orchestratorContext context.Context, vaultStore *vault.Store, fallbackEnabled bool) tea.Cmd {
	return func() tea.Msg {
		return vaultProbeResultMessage{err: vaultStore.Probe(orchestratorContext, fallbackEnabled)}
	}
}

// vaultLoadSessionCommand returns a tea.Cmd that reads the stored last.fm session key and account username.
func vaultLoadSessionCommand(vaultStore *vault.Store) tea.Cmd {
	return func() tea.Msg {
		sessionKey, keyErr := vaultReadValue(vaultStore, scrobble.StorageService, scrobble.StorageSessionKey)
		username, usernameErr := vaultReadValue(vaultStore, scrobble.StorageService, scrobble.StorageUsername)
		if keyErr != nil || usernameErr != nil {
			return vaultSessionLoadResultMessage{}
		}

		return vaultSessionLoadResultMessage{sessionKey: sessionKey, username: username}
	}
}

// initializationLoadLibraryCacheCommand returns a tea.Cmd that attempts to load a local database of cache'd files.
func initializationLoadLibraryCacheCommand() tea.Cmd {
	return func() tea.Msg {
		cache, err := audio.LoadCache()
		if err != nil {
			return initializationLoadLibraryCacheResultMessage{
				library: audio.NewLibrary(),
				err:     err,
			}
		}

		library := audio.NewLibrary()
		if len(cache) > 0 {
			library.File = cache
		}

		return initializationLoadLibraryCacheResultMessage{
			library: library,
			err:     nil,
		}
	}
}

// coverLoadCommand resolves one album cover and downscales it into the cache thumbnail.
func coverLoadCommand(ctx context.Context, target cover.LoadTarget) tea.Cmd {
	return func() tea.Msg {
		loadedImage, err := audio.LoadAlbumCover(ctx, target.TrackPaths)

		return coverLoadedMessage{
			albumKey:   target.AlbumKey,
			trackPaths: target.TrackPaths,
			image:      cover.Thumbnail(loadedImage),
			err:        err,
		}
	}
}

// coverTransmitCommand encodes one album's cached cover, or the placeholder, for the terminal.
func coverTransmitCommand(transmission cover.Transmission, coverColumns int, coverRows int) tea.Cmd {
	return func() tea.Msg {
		source := transmission.Source
		if source == nil {
			source = cover.Placeholder()
		}
		if source == nil {
			return coverTransmittedMessage{
				albumKey:        transmission.AlbumKey,
				trackPaths:      transmission.TrackPaths,
				generation:      transmission.Generation,
				imageID:         transmission.ImageID,
				cellPixelWidth:  transmission.CellPixelWidth,
				cellPixelHeight: transmission.CellPixelHeight,
				err:             errors.New("[ui:coverTransmitCommand] placeholder cover cannot be decoded"),
			}
		}

		fitted := cover.Fit(source, coverColumns*transmission.CellPixelWidth, coverRows*transmission.CellPixelHeight)
		raw, err := terminal.EncodeGraphics(fitted, transmission.ImageID, coverColumns, coverRows)

		return coverTransmittedMessage{
			albumKey:        transmission.AlbumKey,
			trackPaths:      transmission.TrackPaths,
			generation:      transmission.Generation,
			imageID:         transmission.ImageID,
			cellPixelWidth:  transmission.CellPixelWidth,
			cellPixelHeight: transmission.CellPixelHeight,
			raw:             raw,
			err:             err,
		}
	}
}

// deleteCoverImagesCommand returns the kitty delete sequence for the given image ids.
func deleteCoverImagesCommand(imageIDs []int) tea.Cmd {
	return tea.Raw(terminal.DeleteGraphics(imageIDs))
}

// metatagsLoadCommand reads a track's metatags without blocking Update.
func metatagsLoadCommand(
	orchestratorContext context.Context,
	generation uint64,
	state uiState,
	trackPath string,
) tea.Cmd {
	return func() tea.Msg {
		metatags, err := audio.LoadMetatags(orchestratorContext, trackPath)

		return metatagsLoadedMessage{
			state:      state,
			trackPath:  trackPath,
			metatags:   metatags,
			err:        err,
			generation: generation,
		}
	}
}

// metatagsSaveCommand writes a track's changed properties and reads the file again without blocking Update.
func metatagsSaveCommand(
	orchestratorContext context.Context,
	trackPath string,
	changes audio.Metatags,
) tea.Cmd {
	return func() tea.Msg {
		metatags, audioFile, err := audio.SaveMetatags(orchestratorContext, trackPath, changes)

		return metatagsSavedMessage{
			trackPath: trackPath,
			metatags:  metatags,
			audioFile: audioFile,
			err:       err,
		}
	}
}

// musicBrainzMetatagsStartCommand launches the MusicBrainz lookup goroutine and returns a StartMessage.
func musicBrainzMetatagsStartCommand(
	orchestratorContext context.Context,
	generation uint64,
	trackPath string,
	musicBrainzClient *musicbrainzapi.Client,
	metatags audio.Metatags,
	maxAttempts int,
) tea.Cmd {
	return func() tea.Msg {
		lookupContext, lookupCancel := context.WithCancel(orchestratorContext)
		progress := musicbrainzapi.NewLookupProgress(maxAttempts)

		resultChannel := make(chan musicBrainzMetatagsResultMessage, 1)
		go func() {
			defer lookupCancel()

			metadata, err := musicBrainzClient.Lookup(lookupContext, metatags, maxAttempts, progress)

			resultChannel <- musicBrainzMetatagsResultMessage{
				generation: generation,
				trackPath:  trackPath,
				metadata:   metadata,
				err:        err,
			}
		}()

		return musicBrainzMetatagsStartMessage{
			progress:     progress,
			result:       resultChannel,
			lookupCancel: lookupCancel,
			generation:   generation,
			trackPath:    trackPath,
			metatags:     metatags,
		}
	}
}

// musicBrainzProposalStartCommand launches an automatic lookup for the playing track and returns a StartMessage.
func musicBrainzProposalStartCommand(
	orchestratorContext context.Context,
	generation uint64,
	trackPath string,
	musicBrainzClient *musicbrainzapi.Client,
	maxAttempts int,
) tea.Cmd {
	return func() tea.Msg {
		lookupContext, lookupCancel := context.WithCancel(orchestratorContext)

		resultChannel := make(chan musicBrainzProposalResultMessage, 1)
		go func() {
			defer lookupCancel()

			metatags, err := audio.LoadMetatags(lookupContext, trackPath)
			var metadata musicbrainzapi.TrackMetadata
			if err == nil {
				metadata, err = musicBrainzClient.Lookup(lookupContext, metatags, maxAttempts, nil)
			}

			resultChannel <- musicBrainzProposalResultMessage{
				generation: generation,
				trackPath:  trackPath,
				metatags:   metatags,
				metadata:   metadata,
				err:        err,
			}
		}()

		return musicBrainzProposalStartMessage{
			result:       resultChannel,
			lookupCancel: lookupCancel,
			generation:   generation,
			trackPath:    trackPath,
		}
	}
}

// waitForMusicBrainzProposalResultCommand blocks on the automatic lookup result channel so the result re-enters Update when ready.
func waitForMusicBrainzProposalResultCommand(result <-chan musicBrainzProposalResultMessage) tea.Cmd {
	return func() tea.Msg {
		return <-result
	}
}

// waitForMusicBrainzMetatagsResultCommand blocks on the lookup result channel so the result re-enters Update when ready.
func waitForMusicBrainzMetatagsResultCommand(result <-chan musicBrainzMetatagsResultMessage) tea.Cmd {
	return func() tea.Msg {
		return <-result
	}
}

// discoverFilesStartCommand launches the discovery goroutine and returns a StartMessage carrying the discovery's
// DiscoveryProgress reporter and cancel func.
func discoverFilesStartCommand(
	orchestratorContext context.Context,
	generation uint64,
	rootPaths []string,
	library *audio.Library,
	onlyNew bool,
) tea.Cmd {
	return func() tea.Msg {
		progress := audio.NewDiscoveryProgress()
		discoveryContext, discoveryCancel := context.WithCancel(orchestratorContext)

		resultChannel := make(chan discoverFilesResultMessage, 1)
		go func() {
			_, err := audio.DiscoverFiles(discoveryContext, rootPaths, library, progress)

			resultChannel <- discoverFilesResultMessage{
				library:    library,
				progress:   progress,
				err:        err,
				generation: generation,
				onlyNew:    onlyNew,
			}
		}()

		return discoverFilesStartMessage{
			progress:        progress,
			result:          resultChannel,
			discoveryCancel: discoveryCancel,
			generation:      generation,
			onlyNew:         onlyNew,
		}
	}
}

// waitForDiscoverResultCommand blocks on the discovery goroutine's result and forwards it into Update once received.
func waitForDiscoverResultCommand(result <-chan discoverFilesResultMessage) tea.Cmd {
	return func() tea.Msg {
		return <-result
	}
}

// waitForMetatagResultCommand blocks on the metatag parse goroutine's result and forwards it into Update once received.
func waitForMetatagResultCommand(result <-chan metatagParseResultMessage) tea.Cmd {
	return func() tea.Msg {
		return <-result
	}
}

// discoveryProgressTickCommand ticks the discovery progress reporter every discoveryProgressTickInterval while the discovery phase runs.
func discoveryProgressTickCommand(progress *audio.DiscoveryProgress, generation uint64) tea.Cmd {
	return tea.Tick(discoveryProgressTickInterval, func(time.Time) tea.Msg {
		return discoveryProgressTickMessage{
			progress:   progress,
			generation: generation,
		}
	})
}

// parseFilesMetatagStartCommand launches the metatag parse over the given file snapshot. The library travels along so
// the result handler can swap it into the UI model when the pipeline succeeds.
func parseFilesMetatagStartCommand(
	parseContext context.Context,
	generation uint64,
	library *audio.Library,
	files []*audio.AudioFile,
	progress *audio.DiscoveryProgress,
) tea.Cmd {
	return func() tea.Msg {
		resultChannel := make(chan metatagParseResultMessage, 1)
		go func() {
			parsedCount, err := audio.ParseFiles(parseContext, files, progress)

			resultChannel <- metatagParseResultMessage{
				library:     library,
				parsedCount: parsedCount,
				err:         err,
				generation:  generation,
			}
		}()

		return metatagParseStartMessage{
			progress:   progress,
			result:     resultChannel,
			generation: generation,
		}
	}
}

// playbackProgressTickCommand ticks the progress bar every playbackProgressTickInterval while a track plays.
func playbackProgressTickCommand(generation uint64) tea.Cmd {
	return tea.Tick(playbackProgressTickInterval, func(time.Time) tea.Msg {
		return playbackProgressTickMessage{generation: generation}
	})
}

// notificationExpireCommand returns a tea.Cmd that emits notificationExpireMessage after a notification's lifetime ends.
func notificationExpireCommand() tea.Cmd {
	return tea.Tick(notification.Lifetime, func(time.Time) tea.Msg {
		return notificationExpireMessage{}
	})
}

// appStateLoadCommand returns a tea.Cmd that reads the persisted application state. restoreQueue says whether the loaded
// library can resolve the persisted queue paths.
func appStateLoadCommand(appStateStore *appstate.Store, restoreQueue bool) tea.Cmd {
	return func() tea.Msg {
		state, err := appStateStore.Load()
		return appStateLoadResultMessage{state: state, err: err, restoreQueue: restoreQueue}
	}
}

// appStateSaveTickCommand waits for the state change and reports the revision to persist.
func appStateSaveTickCommand(revision uint64) tea.Cmd {
	return tea.Tick(appStateSaveDebounceInterval, func(time.Time) tea.Msg {
		return appStateSaveTickMessage{revision: revision}
	})
}

// appStateSaveCommand returns a tea.Cmd that writes the given state under its revision.
func appStateSaveCommand(appStateStore *appstate.Store, revision uint64, state appstate.State) tea.Cmd {
	return func() tea.Msg {
		return appStateSaveResultMessage{err: appStateStore.Save(revision, state)}
	}
}

// playbackLoadPausedCommand runs the player's paused load without blocking Update.
func playbackLoadPausedCommand(player *audio.Player, filePath string, trackTitle string) tea.Cmd {
	return func() tea.Msg {
		return playbackLoadPausedResultMessage{
			trackTitle: trackTitle,
			filePath:   filePath,
			err:        player.LoadPaused(filePath),
		}
	}
}

// playbackToggleCommand runs the player's play or pause call without blocking Update. It samples how long the displaced
// track played before the player swaps it out.
func playbackToggleCommand(player *audio.Player, filePath string, trackTitle string, isNextTrack bool) tea.Cmd {
	return func() tea.Msg {
		displacedPlayedSeconds := player.PlayedSeconds()
		isResume := player.HoldsTrack(filePath) && player.IsPaused()
		isPaused, err := player.Play(filePath)

		return playbackResultMessage{
			trackTitle:             trackTitle,
			filePath:               filePath,
			err:                    err,
			isPaused:               isPaused,
			isNextTrack:            isNextTrack,
			isResume:               isResume,
			displacedPlayedSeconds: displacedPlayedSeconds,
		}
	}
}

// lastfmGetTokenStartCommand launches the last.fm auth get-token goroutine and returns a StartMessage carrying the auth's
// cancel func, the generation tagging this auth, and the result channel a waiter command blocks on.
func lastfmGetTokenStartCommand(
	orchestratorContext context.Context,
	generation uint64,
	scrobbleClient *scrobble.Client,
) tea.Cmd {
	return func() tea.Msg {
		authContext, authCancel := context.WithCancel(orchestratorContext)

		resultChannel := make(chan lastfmGetTokenResultMessage, 1)
		go func() {
			token, err := scrobbleClient.GetToken(authContext)

			resultChannel <- lastfmGetTokenResultMessage{
				token:      token,
				err:        err,
				generation: generation,
			}
		}()

		return lastfmGetTokenStartMessage{
			result:     resultChannel,
			authCancel: authCancel,
			generation: generation,
		}
	}
}

// waitForLastfmGetTokenResultCommand blocks on the auth result channel so the result re-enters Update when ready.
func waitForLastfmGetTokenResultCommand(result <-chan lastfmGetTokenResultMessage) tea.Cmd {
	return func() tea.Msg {
		return <-result
	}
}

// lastfmGetSessionStartCommand launches the last.fm session poll goroutine and returns a StartMessage carrying the auth's
// cancel func, the generation tagging this auth, and the result channel a waiter command blocks on.
func lastfmGetSessionStartCommand(
	orchestratorContext context.Context,
	generation uint64,
	scrobbleClient *scrobble.Client,
	token string,
) tea.Cmd {
	return func() tea.Msg {
		authContext, authCancel := context.WithCancel(orchestratorContext)

		resultChannel := make(chan lastfmGetSessionResultMessage, 1)
		go func() {
			sessionKey, username, err := scrobbleClient.PollSession(authContext, token)

			resultChannel <- lastfmGetSessionResultMessage{
				sessionKey: sessionKey,
				username:   username,
				err:        err,
				generation: generation,
			}
		}()

		return lastfmGetSessionStartMessage{
			result:     resultChannel,
			authCancel: authCancel,
			generation: generation,
		}
	}
}

// waitForLastfmGetSessionResultCommand blocks on the session result channel so the result re-enters Update when ready.
func waitForLastfmGetSessionResultCommand(result <-chan lastfmGetSessionResultMessage) tea.Cmd {
	return func() tea.Msg {
		return <-result
	}
}

// browserOpenCommand opens the given URL in the operating system's default handler.
func browserOpenCommand(url string) tea.Cmd {
	return func() tea.Msg {
		_ = openWithSystemHandler(url)

		return nil
	}
}

// openConfigDirectoryCommand opens the user's config directory in the operating system's file manager.
func openConfigDirectoryCommand() tea.Cmd {
	return func() tea.Msg {
		directory, err := config.Directory()
		if err != nil {
			return configDirectoryOpenResultMessage{err: err}
		}

		return configDirectoryOpenResultMessage{err: openWithSystemHandler(directory)}
	}
}

// nowPlayingCommand runs the last.fm now-playing notification without blocking Update.
func nowPlayingCommand(
	orchestratorContext context.Context,
	scrobbleClient *scrobble.Client,
	track scrobble.NowPlayingTrack,
) tea.Cmd {
	return func() tea.Msg {
		return nowPlayingResultMessage{err: scrobbleClient.UpdateNowPlaying(orchestratorContext, track)}
	}
}

// scrobbleCommand runs the last.fm scrobble without blocking Update.
func scrobbleCommand(
	orchestratorContext context.Context,
	scrobbleClient *scrobble.Client,
	track scrobble.ScrobbleTrack,
) tea.Cmd {
	return func() tea.Msg {
		return scrobbleResultMessage{err: scrobbleClient.Scrobble(orchestratorContext, track)}
	}
}

// lastfmStoreSessionCommand persists the last.fm session key and username, reporting the failed operation and its cause.
func lastfmStoreSessionCommand(vaultStore *vault.Store, sessionKey string, username string) tea.Cmd {
	return func() tea.Msg {
		storeError := vaultStore.Set(scrobble.StorageService, scrobble.StorageSessionKey, sessionKey)
		storeError = errors.Join(
			storeError,
			vaultStore.Set(scrobble.StorageService, scrobble.StorageUsername, username),
		)

		return vaultWriteResultMessage{operation: "store the last.fm session", err: storeError}
	}
}

// lastfmClearSessionCommand removes the last.fm session key and username, reporting the failed operation and its cause.
func lastfmClearSessionCommand(vaultStore *vault.Store) tea.Cmd {
	return func() tea.Msg {
		deleteError := vaultStore.Delete(scrobble.StorageService, scrobble.StorageSessionKey)
		deleteError = errors.Join(deleteError, vaultStore.Delete(scrobble.StorageService, scrobble.StorageUsername))

		return vaultWriteResultMessage{operation: "clear the last.fm session", err: deleteError}
	}
}

// vaultReadValue reads a secret from the vault, normalizing a missing secret into an empty value and no error.
func vaultReadValue(vaultStore *vault.Store, service string, key string) (string, error) {
	value, err := vaultStore.Get(service, key)
	if err != nil && errors.Is(err, vault.ErrNotFound) {
		return "", nil
	}

	return value, err
}

// openWithSystemHandler hands target, a path or URL, to the operating system's default handler and waits for it to exit.
func openWithSystemHandler(target string) error {
	var command *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", target)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		command = exec.Command("xdg-open", target)
	}

	if err := command.Run(); err != nil {
		return fmt.Errorf("[ui:openWithSystemHandler] open %q: %w", target, err)
	}

	return nil
}
