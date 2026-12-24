package ui

import (
	"context"
	"image"

	"wired/internal/core/appstate"
	"wired/internal/core/audio"
	"wired/internal/core/config"
	"wired/internal/core/musicbrainzapi"
)

// configLoadOrigin tags which lifecycle triggered a config load, deciding whether the startup pipeline continues and
// whether user-facing notifications are pushed.
type configLoadOrigin int

const (
	configLoadOriginInit configLoadOrigin = iota
	configLoadOriginUser
)

// configLoadedMessage is produced by configLoadCommand when config.Load completes, for any origin.
type configLoadedMessage struct {
	config              *config.Config
	isConfigDefaults    bool
	invalidLibraryPaths []string
	err                 error
	origin              configLoadOrigin
}

// configSaveResultMessage is produced by configSaveCommand when persisting the config file.
type configSaveResultMessage struct {
	err error
}

// configDirectoryOpenResultMessage is produced by openConfigDirectoryCommand when the file explorer launch settles.
type configDirectoryOpenResultMessage struct {
	err error
}

// initializationLoadLibraryCacheResultMessage is produced by initializationLoadLibraryCacheCommand when the library
// cache lookup completes.
type initializationLoadLibraryCacheResultMessage struct {
	library *audio.Library
	err     error
}

// discoverFilesStartMessage is produced on demand by the user. It carries the cancel func that the cancel path shares,
// the DiscoveryProgress the discovery reports through, and the result channel a waiter command blocks on.
type discoverFilesStartMessage struct {
	progress        *audio.DiscoveryProgress
	result          <-chan discoverFilesResultMessage
	discoveryCancel context.CancelFunc
	generation      uint64
	onlyNew         bool
}

// discoverFilesResultMessage is produced when the discovery finishes, carrying the discovered files and the shared
// progress reporter the metatag parse continues on.
type discoverFilesResultMessage struct {
	library    *audio.Library
	progress   *audio.DiscoveryProgress
	err        error
	generation uint64
	onlyNew    bool
}

// metatagParseStartMessage is produced on demand by the user. It carries the DiscoveryProgress the parse reports
// through and the result channel a waiter command blocks on.
type metatagParseStartMessage struct {
	progress   *audio.DiscoveryProgress
	result     <-chan metatagParseResultMessage
	generation uint64
}

// discoveryProgressTickMessage is produced by discoveryProgressTickCommand on each tick while a discovery phase runs,
// carrying the progress reporter to read, and the generation of the discovery phase it belongs to.
type discoveryProgressTickMessage struct {
	progress   *audio.DiscoveryProgress
	generation uint64
}

// metatagParseResultMessage is produced when the metatag parse finishes, carrying the library the pipeline filled, the
// count of files it attempted, and any failure.
type metatagParseResultMessage struct {
	library     *audio.Library
	parsedCount int
	err         error
	generation  uint64
}

// coverLoadedMessage is produced when an album's cover lookup finishes.
type coverLoadedMessage struct {
	albumKey   string
	trackPaths []string
	image      image.Image
	err        error
}

// coverTransmittedMessage is produced when an album's cover bitmap is encoded for the terminal.
type coverTransmittedMessage struct {
	albumKey        string
	trackPaths      []string
	generation      uint64
	imageID         int
	cellPixelWidth  int
	cellPixelHeight int
	raw             string
	err             error
}

// coverAppliedMessage is produced after a cover bitmap is written to the terminal.
type coverAppliedMessage struct {
	albumKey        string
	generation      uint64
	imageID         int
	cellPixelWidth  int
	cellPixelHeight int
}

// notificationExpireMessage is produced by notificationExpireCommand after a notification's lifetime ends.
type notificationExpireMessage struct{}

// playbackResultMessage is produced by playbackToggleCommand once the player answers a play or pause request. It carries
// how many seconds of the displaced track were listened to before the swap.
type playbackResultMessage struct {
	trackTitle             string
	filePath               string
	err                    error
	isPaused               bool
	isNextTrack            bool
	isResume               bool
	displacedPlayedSeconds float64
}

// trackEndedMessage is produced by the playlist's track-end routine when the player reports a track that finished naturally.
type trackEndedMessage struct {
	trackPath string
}

// playbackProgressTickMessage is produced by playbackProgressTickCommand on each tick while a track plays, carrying the
// generation of the play it belongs to.
type playbackProgressTickMessage struct {
	generation uint64
}

// lastfmGetTokenStartMessage is produced on demand by the user. It carries the cancel func that the cancel path shares,
// the generation tagging this auth, and the result channel a waiter command blocks on.
type lastfmGetTokenStartMessage struct {
	result     <-chan lastfmGetTokenResultMessage
	authCancel context.CancelFunc
	generation uint64
}

// lastfmGetTokenResultMessage is produced when the last.fm auth finishes, carrying the account token it obtained.
type lastfmGetTokenResultMessage struct {
	token      string
	err        error
	generation uint64
}

// lastfmGetSessionStartMessage is produced on demand by the user after the authorization URL is opened. It carries the
// cancel func that the cancel path shares, the generation tagging this auth, and the result channel a waiter command blocks on.
type lastfmGetSessionStartMessage struct {
	result     <-chan lastfmGetSessionResultMessage
	authCancel context.CancelFunc
	generation uint64
}

// lastfmGetSessionResultMessage is produced when the last.fm session poll finishes, carrying the session key and the
// account username it obtained.
type lastfmGetSessionResultMessage struct {
	sessionKey string
	username   string
	err        error
	generation uint64
}

// vaultProbeResultMessage is produced by vaultProbeCommand once the secret store probe settles, carrying the probe's failure
// when the store did not answer.
type vaultProbeResultMessage struct {
	err error
}

// vaultSessionLoadResultMessage is produced by vaultLoadSessionCommand once the stored last.fm session has been read,
// carrying the session key and account username when both are present.
type vaultSessionLoadResultMessage struct {
	sessionKey string
	username   string
}

// vaultWriteResultMessage is produced when a last.fm vault write or delete finishes.
type vaultWriteResultMessage struct {
	operation string
	err       error
}

// nowPlayingResultMessage is produced by nowPlayingCommand once the last.fm now-playing notification is answered.
type nowPlayingResultMessage struct {
	err error
}

// scrobbleResultMessage is produced by scrobbleCommand once the last.fm scrobble is answered.
type scrobbleResultMessage struct {
	err error
}

// appStateLoadResultMessage is produced by appStateLoadCommand once the persisted application state has been read.
type appStateLoadResultMessage struct {
	state        *appstate.State
	err          error
	restoreQueue bool
}

// appStateSaveTickMessage is produced by appStateSaveTickCommand after a state change.
type appStateSaveTickMessage struct {
	revision uint64
}

// appStateSaveResultMessage is produced by appStateSaveCommand after a debounced state write.
type appStateSaveResultMessage struct {
	err error
}

// playbackLoadPausedResultMessage is produced by playbackLoadPausedCommand once the player answers a paused load.
type playbackLoadPausedResultMessage struct {
	trackTitle string
	filePath   string
	err        error
}

// metatagsLoadedMessage is produced by metatagsLoadCommand once a track's metatags have been read.
type metatagsLoadedMessage struct {
	state      uiState
	trackPath  string
	metatags   audio.Metatags
	err        error
	generation uint64
}

// metatagsSavedMessage is produced by metatagsSaveCommand once a track's edited metatags have been written and read again.
type metatagsSavedMessage struct {
	trackPath string
	metatags  audio.Metatags
	audioFile *audio.AudioFile
	err       error
}

// musicBrainzMetatagsStartMessage is produced on demand by the user. It carries the cancel func that the cancel path shares,
// the generation tagging this lookup, the track path and metatags the overlay opens with, the lookup progress reporter,
// and the result channel a waiter command blocks on.
type musicBrainzMetatagsStartMessage struct {
	progress     *musicbrainzapi.LookupProgress
	result       <-chan musicBrainzMetatagsResultMessage
	lookupCancel context.CancelFunc
	generation   uint64
	trackPath    string
	metatags     audio.Metatags
}

// musicBrainzMetatagsResultMessage is produced when the MusicBrainz lookup settles, carrying the resolved metadata.
type musicBrainzMetatagsResultMessage struct {
	generation uint64
	trackPath  string
	metadata   musicbrainzapi.TrackMetadata
	err        error
}

// musicBrainzProposalStartMessage is produced when an automatic lookup starts for the playing track.
type musicBrainzProposalStartMessage struct {
	result       <-chan musicBrainzProposalResultMessage
	lookupCancel context.CancelFunc
	generation   uint64
	trackPath    string
}

// musicBrainzProposalResultMessage is produced when an automatic MusicBrainz lookup settles.
type musicBrainzProposalResultMessage struct {
	generation uint64
	trackPath  string
	metatags   audio.Metatags
	metadata   musicbrainzapi.TrackMetadata
	err        error
}
