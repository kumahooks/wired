package ui

import "time"

// The view is drawn based on these states below.
type uiState uint8

const (
	uiBootstrapping uiState = iota
	uiInitializing
	uiLibrary
	uiPlaylist
	uiLogs
)

// uiOverlay is the modal view overlay drawn on top of the active state, if any.
type uiOverlay uint8

const (
	overlayNone uiOverlay = iota
	overlayLibraryStats
	overlayLastfm
	overlayMetatags
	overlayMusicBrainz
	overlayOnboarding
)

// Constants for the UI dimensions.
const (
	minWindowHeight = 20
	minWindowWidth  = 20
)

// volumeStepPercent is how much a volume up or down action changes the playback volume.
const volumeStepPercent = 5

// discoveryProgressTickInterval is how often the UI ticks the discovery progress reporter while a discovery is running.
const discoveryProgressTickInterval = 100 * time.Millisecond

// playbackProgressTickInterval is how often the UI refreshes the progress bar while a track is playing.
const playbackProgressTickInterval = 500 * time.Millisecond

// appStateSaveDebounceInterval is how long a state change waits for the change burst to settle before being written.
const appStateSaveDebounceInterval = 500 * time.Millisecond

// fogOpaqueFactor is how far the base view's cell colors fade toward the surface color while an overlay is open.
const fogOpaqueFactor = 0.95
