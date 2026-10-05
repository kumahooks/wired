package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"wired/internal/app/components/notification"
	"wired/internal/core/audio"
	"wired/internal/core/config"
	"wired/internal/core/scrobble"
)

// configLoadCommand returns a tea.Cmd that loads config from disk into a fresh *Config. The origin tag travels with the
// result so the handler can pick the right feedback surface (initialization logs vs push notifications).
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

// notificationExpireCommand returns a tea.Cmd that emits notificationExpireMessage after a notification's lifetime ends.
func notificationExpireCommand() tea.Cmd {
	return tea.Tick(notification.Lifetime, func(time.Time) tea.Msg {
		return notificationExpireMessage{}
	})
}

// playbackToggleCommand runs the player's play or pause call off the tea goroutine.
func playbackToggleCommand(player *audio.Player, filePath string, trackTitle string, isNextTrack bool) tea.Cmd {
	return func() tea.Msg {
		isPaused, err := player.Play(filePath)

		return playbackResultMessage{
			trackTitle:  trackTitle,
			filePath:    filePath,
			err:         err,
			isPaused:    isPaused,
			isNextTrack: isNextTrack,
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
