package audio

import (
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testTone = "testdata/test_tone.wav"

// closingDecoder counts Close calls so decoder lifecycle assertions can observe them.
type closingDecoder struct {
	beep.StreamSeekCloser
	closeCount atomic.Int64
}

func (decoder *closingDecoder) Close() error {
	decoder.closeCount.Add(1)
	return decoder.StreamSeekCloser.Close()
}

// failingStreamer refuses every Stream.
type failingStreamer struct{}

func (streamer failingStreamer) Stream(samples [][2]float64) (int, bool) { return 0, false }

func (streamer failingStreamer) Err() error { return nil }

// drainPipeline Streams the playing track until it runs out, which clears the trackStream.
func drainPipeline(t *testing.T, stream *trackStream) {
	t.Helper()

	samples := make([][2]float64, 64)

	speaker.Lock()
	for stream.loaded() {
		stream.Stream(samples)
	}
	speaker.Unlock()
}

// newPlayerForTest returns a "mute" live player.
func newPlayerForTest(t *testing.T) *Player {
	t.Helper()

	player := &Player{
		speakerSampleRate: beep.SampleRate(speakerSampleRate),
		endedChannel:      make(chan *trackPipeline, 1),
		trackEndedChannel: make(chan string, 1),
		drainDoneChannel:  make(chan struct{}),
		terminatedChannel: make(chan struct{}),
	}
	player.source = newTrackStream(player.endedChannel)
	player.ctrl = &beep.Ctrl{Streamer: player.source}
	go player.drainEnded()

	speaker.Play(player.ctrl)

	return player
}

func TestTerminatedPlayerIsDeadOnArrival(t *testing.T) {
	cause := fmt.Errorf("speaker dead")
	player := terminatedPlayer(cause)

	require.NotNil(t, player)
	assert.ErrorIs(t, player.Err(), cause)

	isPaused, playErr := player.Play("/music/track.flac")
	assert.False(t, isPaused)
	require.Error(t, playErr)
	assert.ErrorIs(t, playErr, cause)
	assert.Contains(t, playErr.Error(), "player terminated")

	assert.NotPanics(t, player.Close, "Close on an already terminated player must not panic")
}

func TestClosingErrorWording(t *testing.T) {
	withCause := &Player{terminatedChannel: make(chan struct{})}
	withCause.setTerminatedErr(fmt.Errorf("speaker failed"))

	err := withCause.closingError("[audio:Play]")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "player terminated")
	assert.Contains(t, err.Error(), "speaker failed")

	withoutCause := &Player{terminatedChannel: make(chan struct{})}
	err = withoutCause.closingError("[audio:Play]")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "player is closed")
}

func TestZeroValuePlayerIsSafe(t *testing.T) {
	player := &Player{}

	assert.Error(t, player.Err(), "Err should report the uninitialized player")

	isPaused, err := player.Play("/music/track.flac")
	assert.False(t, isPaused)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	assert.NotPanics(t, player.Close, "Close on an uninitialized player must not panic")
}

// positionedDecoder is a decoder stub reporting a fixed position and never draining, so PlayedSeconds can be tested
// without the audio callback moving or clearing it.
type positionedDecoder struct {
	position int
}

func (decoder *positionedDecoder) Stream(samples [][2]float64) (int, bool) { return len(samples), true }

func (decoder *positionedDecoder) Err() error { return nil }

func (decoder *positionedDecoder) Len() int { return 0 }

func (decoder *positionedDecoder) Position() int { return decoder.position }

func (decoder *positionedDecoder) Seek(int) error { return nil }

func (decoder *positionedDecoder) Close() error { return nil }

func TestPlayedSecondsFromDecoderPosition(t *testing.T) {
	player := newPlayerForTest(t)
	defer player.Close()

	// 8820 samples at 22050 Hz is 0.4 seconds. A conversion through the 44100 Hz speaker rate would report 0.2 seconds.
	decoder := &positionedDecoder{position: 8820}
	player.source.pipeline.Store(&trackPipeline{
		streamer:   decoder,
		decoder:    decoder,
		filePath:   "track.flac",
		sampleRate: beep.SampleRate(22050),
	})

	played := player.PlayedSeconds()
	assert.InDelta(
		t,
		0.4,
		played,
		0.0001,
		"PlayedSeconds must convert through the decoder's own rate, not the speaker's",
	)
}

func TestPlayedSecondsIsZeroWhenIdle(t *testing.T) {
	player := newPlayerForTest(t)
	defer player.Close()

	assert.Zero(t, player.PlayedSeconds())
	assert.Zero(t, (&Player{}).PlayedSeconds())
}

func TestStopDropsTrackAndKeepsPlayerAlive(t *testing.T) {
	player := newPlayerForTest(t)
	defer player.Close()

	countingDecoder, _, err := openDecoder(testTone)
	require.NoError(t, err)
	decoder := &closingDecoder{StreamSeekCloser: countingDecoder}

	stream := player.source
	stream.pipeline.Store(&trackPipeline{streamer: decoder, decoder: decoder, filePath: testTone})
	player.mutex.Lock()
	player.playedPath = testTone
	player.mutex.Unlock()

	player.Stop()

	assert.Nil(t, stream.pipeline.Load(), "Stop must drop the playing track")
	assert.Equal(t, int64(1), decoder.closeCount.Load(), "Stop must close the dropped track's decoder")

	// the player stays alive, and a later Play loads fresh.
	require.NoError(t, player.Err())

	isPaused, playErr := player.Play(testTone)
	require.NoError(t, playErr)
	assert.False(t, isPaused, "a play after Stop must load fresh, not toggle pause")
}

func TestStopOnIdleAndTerminatedPlayersIsSafe(t *testing.T) {
	idlePlayer := &Player{}
	assert.NotPanics(t, idlePlayer.Stop, "Stop on an uninitialized player must not panic")

	deadPlayer := terminatedPlayer(fmt.Errorf("speaker dead"))
	assert.NotPanics(t, deadPlayer.Stop, "Stop on a terminated player must not panic")
}

func TestPlayLoadsAndThenTogglesPauseOnTheSamePath(t *testing.T) {
	player := newPlayerForTest(t)
	defer player.Close()

	trackPath := testTone

	// Fresh path loads the track.
	isPaused, err := player.Play(trackPath)
	require.NoError(t, err)
	assert.False(t, isPaused)
	assert.True(t, player.source.loaded())

	// The load sets the pipeline path.
	pipeline := player.source.pipeline.Load()
	require.NotNil(t, pipeline)
	assert.Equal(t, trackPath, pipeline.filePath)

	// Same path while still playing toggles pause instead of reloading.
	isPaused, err = player.Play(trackPath)
	require.NoError(t, err)
	assert.True(t, isPaused)

	isPaused, err = player.Play(trackPath)
	require.NoError(t, err)
	assert.False(t, isPaused)
}

func TestLoadPausedHoldsTheTrackUntilPlayed(t *testing.T) {
	player := newPlayerForTest(t)
	defer player.Close()

	require.NoError(t, player.LoadPaused(testTone))
	assert.True(t, player.HasTrack())
	assert.True(t, player.IsPaused())

	elapsed, _ := player.Progress()
	assert.Zero(t, elapsed, "a paused load must not consume the track")

	isPaused, err := player.Play(testTone)
	require.NoError(t, err)
	assert.False(t, isPaused, "playing the paused track must unpause it")
	assert.False(t, player.IsPaused())
}

func TestPlayAfterNaturalEndLoadsFresh(t *testing.T) {
	player := newPlayerForTest(t)
	defer player.Close()

	trackPath := testTone
	_, err := player.Play(trackPath)
	require.NoError(t, err)
	require.True(t, player.source.loaded())

	drainPipeline(t, player.source)

	// The track ended, so replaying the same path is a fresh load, not a pause toggle.
	assert.False(t, player.source.loaded())

	isPaused, err := player.Play(trackPath)
	require.NoError(t, err)
	assert.False(t, isPaused, "replay after end must load fresh, not toggle pause")
}

func TestFreshPlayDropsStaleEndedEvent(t *testing.T) {
	player := newPlayerForTest(t)
	defer player.Close()

	decoder, _, err := openDecoder(testTone)
	require.NoError(t, err)
	player.endedChannel <- &trackPipeline{streamer: decoder, decoder: decoder, filePath: testTone}

	trackPath := testTone
	_, playErr := player.Play(trackPath)
	require.NoError(t, playErr)

	select {
	case <-player.endedChannel:
		t.Fatal("a fresh play must drop the stale end event")
	default:
	}
}

func TestPlayOnClosedPlayerReturnsClosingError(t *testing.T) {
	player := newPlayerForTest(t)

	trackPath := testTone
	_, err := player.Play(trackPath)
	require.NoError(t, err)

	player.Close()

	isPaused, err := player.Play(trackPath)
	assert.False(t, isPaused)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "player is closed")
}

func TestPlayOnClosedEndedChannelDoesNotPanic(t *testing.T) {
	player := newPlayerForTest(t)

	close(player.endedChannel)

	_, err := player.Play("testdata/gone.wav")

	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrUnsupportedFormat)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestTrackStreamEmptyIsSilence(t *testing.T) {
	stream := newTrackStream(make(chan *trackPipeline, 1))

	samples := make([][2]float64, 64)
	n, ok := stream.Stream(samples)

	assert.Equal(t, len(samples), n)
	assert.True(t, ok, "an empty trackStream must keep the speaker alive")
	for _, sample := range samples {
		assert.Zero(t, sample)
	}
}

func TestTrackStreamExhaustedTrackReportsEndAndClears(t *testing.T) {
	decoder, format, err := openDecoder(testTone)
	require.NoError(t, err)

	// A decoder at its last sample reports ok=false on the next Stream, which drives the ended report.
	require.NoError(t, decoder.Seek(decoder.Len()-1))

	ended := make(chan *trackPipeline, 1)
	stream := newTrackStream(ended)
	stream.pipeline.Store(&trackPipeline{streamer: decoder, decoder: decoder, filePath: testTone})

	samples := make([][2]float64, 4)

	for stream.loaded() {
		stream.Stream(samples)
	}

	select {
	case exhausted := <-ended:
		assert.Equal(t, testTone, exhausted.filePath)
		require.NoError(t, exhausted.decoder.Err())
	default:
		t.Fatal("the exhausted track must report its end")
	}

	assert.Equal(t, beep.SampleRate(speakerSampleRate), format.SampleRate)
}

func TestTrackStreamDropsASecondEndWhenUnconsumed(t *testing.T) {
	ended := make(chan *trackPipeline, 1)

	firstDecoder, _, err := openDecoder(testTone)
	require.NoError(t, err)

	countingFirst := &closingDecoder{StreamSeekCloser: firstDecoder}
	stream := newTrackStream(ended)
	stream.ended <- &trackPipeline{streamer: countingFirst, decoder: countingFirst, filePath: "first"}

	secondDecoder, _, err := openDecoder(testTone)
	require.NoError(t, err)

	countingSecond := &closingDecoder{StreamSeekCloser: secondDecoder}
	stream.pipeline.Store(&trackPipeline{streamer: failingStreamer{}, decoder: countingSecond, filePath: "second"})

	samples := make([][2]float64, 4)
	for stream.loaded() {
		stream.Stream(samples)
	}

	received := <-ended
	assert.Equal(t, "first", received.filePath, "the buffered end is kept and the new one is dropped")

	assert.Eventually(t, func() bool {
		return countingSecond.closeCount.Load() == 1
	}, 2*time.Second, 10*time.Millisecond, "the dropped end event must close its decoder")
}

func TestCloseDetachesSourceAndClosesEndedChannel(t *testing.T) {
	player := newPlayerForTest(t)

	trackPath := testTone
	_, err := player.Play(trackPath)
	require.NoError(t, err)

	player.Close()

	assert.Nil(t, player.source.pipeline.Load(), "Close must clear the playing track")

	select {
	case _, ok := <-player.endedChannel:
		assert.False(t, ok, "the ended channel must read as closed right after Close")
	default:
		t.Fatal("the drained wake-up path must already be closed")
	}

	select {
	case <-player.drainDoneChannel:
	case <-time.After(2 * time.Second):
		t.Fatal("the drain goroutine must stop with Close")
	}

	assert.Error(t, player.Err(), "Close must terminate the player")
}

func TestDrainEndedClosesTheDecoder(t *testing.T) {
	decoder, _, err := openDecoder(testTone)
	require.NoError(t, err)

	countingDecoder := &closingDecoder{StreamSeekCloser: decoder}
	ended := make(chan *trackPipeline, 1)

	stream := newTrackStream(ended)
	player := &Player{endedChannel: ended, drainDoneChannel: make(chan struct{})}
	player.source = stream

	go player.drainEnded()

	defer func() {
		close(player.endedChannel)
		<-player.drainDoneChannel
	}()

	ended <- &trackPipeline{streamer: countingDecoder, decoder: countingDecoder, filePath: testTone}

	assert.Eventually(t, func() bool {
		return countingDecoder.closeCount.Load() == 1
	}, 2*time.Second, 10*time.Millisecond, "the drain must close the finished decoder")
}

func TestDrainEndedSignalsTrackEnded(t *testing.T) {
	decoder, _, err := openDecoder(testTone)
	require.NoError(t, err)

	ended := make(chan *trackPipeline, 1)
	trackEnded := make(chan string, 1)

	player := &Player{endedChannel: ended, trackEndedChannel: trackEnded, drainDoneChannel: make(chan struct{})}
	player.source = newTrackStream(ended)

	go player.drainEnded()

	defer func() {
		close(player.endedChannel)
		<-player.drainDoneChannel
	}()

	ended <- &trackPipeline{streamer: decoder, decoder: decoder, filePath: testTone}

	select {
	case trackPath := <-trackEnded:
		assert.Equal(t, testTone, trackPath, "the drain must signal the finished track's file path")
	case <-time.After(2 * time.Second):
		t.Fatal("the drain must signal the track-end channel")
	}
}

func TestCloseClosesTrackEndedAfterDrainExits(t *testing.T) {
	player := newPlayerForTest(t)

	_, err := player.Play(testTone)
	require.NoError(t, err)

	player.Close()

	select {
	case _, ok := <-player.trackEndedChannel:
		assert.False(t, ok, "the track-end channel must read as closed right after Close")
	default:
		t.Fatal("Close must leave the track-end channel closed, after the drain has exited")
	}
}
