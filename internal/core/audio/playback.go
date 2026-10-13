package audio

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
)

// Player drives the beep engine. The speaker plays the track the player holds (trackStream) under a pause switch (ctrl),
// and silence fills the gaps whenever nothing plays.
type Player struct {
	speakerSampleRate beep.SampleRate // the rate the speaker was initialized with.
	ctrl              *beep.Ctrl      // the pause switch over the playing track, wired once when the speaker starts.
	source            *trackStream    // holds the playing track.

	endedChannel      chan *trackPipeline // tracks that ran out report through it.
	trackEndedChannel chan string         // signals the app layer that a track ran out, carrying the track's file path.
	drainDoneChannel  chan struct{}       // closes when the ended drain goroutine has stopped.

	cancelContext  context.Context    // derives from the orchestrator context.
	cancelFunction context.CancelFunc // cancels cancelContext.

	playedPath string // the track believed to be loaded.
	isPaused   bool   // whether that track is believed to be paused.
	mutex      sync.Mutex

	suspendMutex sync.Mutex // guards suspended and the speaker suspend/resume calls.
	isSuspended  bool       // true when speaker.Suspend() has been called.

	volumeFactor     atomic.Int64 // the volume factor, the percent scaled to millionths of full volume.
	volumeBeforeMute atomic.Int64 // the volume percent to restore on unmute, 0 when not muted.

	hasSpeakerStarted bool          // true once this player ran speaker.Play.
	isToggleInFlight  atomic.Bool   // makes a second Play while one is still running fail with ErrBusy.
	closeOnce         sync.Once     // makes Close safe to call twice.
	terminatedChannel chan struct{} // closes when Close has detached the source from the speaker.

	// why the engine died, if it did.
	terminatedErrMutex sync.Mutex
	terminatedErr      error
}

// ErrBusy is returned by Play when another play or pause call is still in flight.
var ErrBusy = errors.New("another play or pause call is in flight")

// startPlayerMutex serializes speaker.Init across StartPlayer calls.
var startPlayerMutex sync.Mutex

// StartPlayer initializes the speaker and starts it playing silence behind a closed pause switch.
func StartPlayer(parent context.Context) *Player {
	cancelContext, cancelFunction := context.WithCancel(parent)

	startPlayerMutex.Lock()
	defer startPlayerMutex.Unlock()

	outputSampleRate := beep.SampleRate(speakerSampleRate)
	outputSampleBufferSize := outputSampleRate.N(speakerBufferMs * time.Millisecond)
	if err := speaker.Init(outputSampleRate, outputSampleBufferSize); err != nil {
		cancelFunction()
		return terminatedPlayer(fmt.Errorf("[audio:StartPlayer] init speaker: %w", err))
	}

	if suspendErr := speaker.Suspend(); suspendErr != nil {
		cancelFunction()
		return terminatedPlayer(fmt.Errorf("[audio:StartPlayer] open audio output: %w", suspendErr))
	}

	player := &Player{
		speakerSampleRate: outputSampleRate,
		endedChannel:      make(chan *trackPipeline, 1),
		trackEndedChannel: make(chan string, 1),
		drainDoneChannel:  make(chan struct{}),
		cancelContext:     cancelContext,
		cancelFunction:    cancelFunction,
		terminatedChannel: make(chan struct{}),
		isSuspended:       true,
		hasSpeakerStarted: true,
	}
	player.source = newTrackStream(player.endedChannel)
	player.ctrl = &beep.Ctrl{Streamer: player.source}
	player.volumeFactor.Store(volumeFactorScale)

	go player.drainEnded()

	speaker.Play(player.ctrl)

	return player
}

// TrackEnded returns the channel signalled with the finished track's file path every time a track exhausts naturally.
func (player *Player) TrackEnded() <-chan string {
	if player.trackEndedChannel == nil {
		trackEnded := make(chan string)
		close(trackEnded)

		return trackEnded
	}

	return player.trackEndedChannel
}

// Err says why the player is dead, or nil while it is still alive.
func (player *Player) Err() error {
	if player.terminatedChannel == nil {
		return fmt.Errorf("[audio:Err] player is not initialized")
	}

	select {
	case <-player.terminatedChannel:
		if cause := player.terminatedCause(); cause != nil {
			return cause
		}

		return fmt.Errorf("[audio:Err] player terminated")
	default:
		return nil
	}
}

// Close stops the speaker, drops the playing track, and shuts the ended channel, waiting for the drain.
func (player *Player) Close() {
	player.closeOnce.Do(func() {
		if player.cancelFunction != nil {
			player.cancelFunction()
		}

		if player.ctrl != nil {
			speaker.Lock()
			player.ctrl.Streamer = nil

			if pipeline := player.source.swap(nil); pipeline != nil {
				_ = pipeline.decoder.Close()
			}
			speaker.Unlock()
		} else if player.source != nil {
			if pipeline := player.source.swap(nil); pipeline != nil {
				_ = pipeline.decoder.Close()
			}
		}

		if player.ctrl != nil {
			player.suspendSpeaker()
		}

		if player.endedChannel != nil {
			close(player.endedChannel)
		}

		if player.drainDoneChannel != nil {
			<-player.drainDoneChannel
		}

		if player.trackEndedChannel != nil {
			close(player.trackEndedChannel)
		}

		if player.terminatedChannel != nil {
			select {
			case <-player.terminatedChannel:
			default:
				close(player.terminatedChannel)
			}
		}
	})
}

// PlayedSeconds returns how many seconds of the current track have actually been listened to.
func (player *Player) PlayedSeconds() float64 {
	elapsed, _ := player.Progress()
	return elapsed.Seconds()
}

// Progress returns how far the playing track is and how long it is, both zero when nothing is loaded.
func (player *Player) Progress() (elapsed time.Duration, total time.Duration) {
	if player.source == nil {
		return 0, 0
	}

	speaker.Lock()
	defer speaker.Unlock()

	pipeline := player.source.pipeline.Load()
	if pipeline == nil || pipeline.sampleRate <= 0 {
		return 0, 0
	}

	return pipeline.sampleRate.D(pipeline.decoder.Position()), pipeline.sampleRate.D(pipeline.decoder.Len())
}

// HasTrack reports whether the speaker currently holds a track, paused or playing.
func (player *Player) HasTrack() bool {
	return player.source != nil && player.source.loaded()
}

// Stop drops the playing track and silences the speaker.
func (player *Player) Stop() {
	if player.terminatedChannel == nil {
		return
	}

	select {
	case <-player.terminatedChannel:
		return
	default:
	}

	player.mutex.Lock()
	player.playedPath = ""
	player.isPaused = false
	player.mutex.Unlock()

	if player.source == nil {
		return
	}

	if player.ctrl != nil {
		speaker.Lock()
		player.ctrl.Paused = true
		if pipeline := player.source.swap(nil); pipeline != nil {
			_ = pipeline.decoder.Close()
		}
		speaker.Unlock()
	} else if pipeline := player.source.swap(nil); pipeline != nil {
		_ = pipeline.decoder.Close()
	}

	player.suspendSpeaker()
}

// Play starts playing the track at filePath. Playing the currently held track toggles its pause instead.
func (player *Player) Play(filePath string) (isPaused bool, err error) {
	if !player.isToggleInFlight.CompareAndSwap(false, true) {
		return false, fmt.Errorf("[audio:Play] %w", ErrBusy)
	}

	defer player.isToggleInFlight.Store(false)

	if player.terminatedChannel == nil {
		return false, fmt.Errorf("[audio:Play] player is not initialized")
	}

	select {
	case <-player.terminatedChannel:
		return false, player.closingError("[audio:Play]")
	default:
	}

	player.mutex.Lock()
	sameTrack := filePath != "" && filePath == player.playedPath && player.source.loaded()
	player.mutex.Unlock()

	if sameTrack {
		return player.togglePause()
	}

	return player.loadTrack(filePath)
}

// drainEnded closes the decoder of every naturally finished track, one at a time, and signals the app layer.
func (player *Player) drainEnded() {
	for pipeline := range player.endedChannel {
		_ = pipeline.decoder.Close()

		if player.trackEndedChannel != nil {
			select {
			case player.trackEndedChannel <- pipeline.filePath:
			default:
				select {
				case <-player.trackEndedChannel:
				default:
				}

				player.trackEndedChannel <- pipeline.filePath
			}
		}
	}

	close(player.drainDoneChannel)
}

// togglePause flips the pause switch of the held track.
func (player *Player) togglePause() (isPaused bool, err error) {
	player.mutex.Lock()
	targetPause := !player.isPaused
	player.isPaused = targetPause
	player.mutex.Unlock()

	speaker.Lock()
	player.ctrl.Paused = targetPause
	speaker.Unlock()

	if targetPause {
		player.suspendSpeaker()
	} else {
		player.resumeSpeaker()
	}

	return targetPause, nil
}

// loadTrack decodes the track and hands it to the speaker.
func (player *Player) loadTrack(filePath string) (isPaused bool, err error) {
	select {
	case stale, ok := <-player.endedChannel:
		if ok {
			_ = stale.decoder.Close()
		}
	default:
	}

	decoder, format, decodeErr := openDecoder(filePath)
	if decodeErr != nil {
		return false, fmt.Errorf("[audio:Play] open decoder: %w", decodeErr)
	}

	stream := beep.Resample(resampleQuality, format.SampleRate, player.speakerSampleRate, decoder)
	volumedStream := newVolumeStream(stream, &player.volumeFactor)

	speaker.Lock()
	select {
	case <-player.terminatedChannel:
		speaker.Unlock()
		_ = decoder.Close()

		return false, player.closingError("[audio:Play]")
	default:
	}

	replaced := player.source.swap(&trackPipeline{
		streamer:   volumedStream,
		decoder:    decoder,
		filePath:   filePath,
		sampleRate: format.SampleRate,
	})

	player.ctrl.Paused = false
	speaker.Unlock()

	player.mutex.Lock()
	player.playedPath = filePath
	player.isPaused = false
	player.mutex.Unlock()

	if replaced != nil {
		_ = replaced.decoder.Close()
	}

	player.resumeSpeaker()

	return false, nil
}

// suspendSpeaker suspends the audio callback goroutine.
func (player *Player) suspendSpeaker() {
	player.suspendMutex.Lock()
	defer player.suspendMutex.Unlock()

	if player.isSuspended || !player.hasSpeakerStarted {
		return
	}

	if err := speaker.Suspend(); err != nil {
		return
	}

	player.isSuspended = true
}

// resumeSpeaker wakes the audio callback up.
func (player *Player) resumeSpeaker() {
	player.suspendMutex.Lock()
	defer player.suspendMutex.Unlock()

	if !player.isSuspended || !player.hasSpeakerStarted {
		return
	}

	if err := speaker.Resume(); err != nil {
		return
	}

	player.isSuspended = false
}

// terminatedCause reads the player's death reason.
func (player *Player) terminatedCause() error {
	player.terminatedErrMutex.Lock()
	defer player.terminatedErrMutex.Unlock()

	return player.terminatedErr
}

// setTerminatedErr stores the player's death reason.
func (player *Player) setTerminatedErr(reason error) {
	player.terminatedErrMutex.Lock()
	defer player.terminatedErrMutex.Unlock()

	player.terminatedErr = reason
}

// closingError explains to a caller that the player gave up mid-command.
func (player *Player) closingError(prefix string) error {
	if cause := player.terminatedCause(); cause != nil {
		return fmt.Errorf("%s player terminated: %w", prefix, cause)
	}

	return fmt.Errorf("%s player is closed", prefix)
}

// terminatedPlayer builds an already dead player, carrying its cause.
func terminatedPlayer(reason error) *Player {
	player := &Player{
		terminatedChannel: make(chan struct{}),
	}

	player.setTerminatedErr(reason)
	close(player.terminatedChannel)

	return player
}
