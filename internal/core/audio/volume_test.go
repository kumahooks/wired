package audio

import (
	"sync/atomic"
	"testing"

	"github.com/gopxl/beep/v2"
	"github.com/stretchr/testify/assert"
)

// muteStream is a fake source handing out fixed samples, for volume scaling reads.
type FakeMuteSource struct {
	samples [][2]float64
}

func (source *FakeMuteSource) Stream(samples [][2]float64) (int, bool) {
	n := copy(samples, source.samples)

	return n, true
}

func (source *FakeMuteSource) Err() error { return nil }

func TestVolumeStreamScalesSamples(t *testing.T) {
	t.Parallel()

	factor := &atomic.Int64{}
	factor.Store(volumeFactorScale / 4)

	source := &FakeMuteSource{samples: [][2]float64{{0.5, -0.25}, {1.0, 1.0}}}
	stream := newVolumeStream(source, factor)

	samples := make([][2]float64, 2)
	n, ok := stream.Stream(samples)

	assert.True(t, ok)
	assert.Equal(t, 2, n)
	assert.InDelta(t, 0.125, samples[0][0], 1e-9)
	assert.InDelta(t, -0.0625, samples[0][1], 1e-9)
	assert.InDelta(t, 0.25, samples[1][0], 1e-9)
	assert.InDelta(t, 0.25, samples[1][1], 1e-9)
}

// fullVolumeFactor builds a shared factor at full volume.
func fullVolumeFactor() *atomic.Int64 {
	factor := &atomic.Int64{}
	factor.Store(volumeFactorScale)

	return factor
}

func TestVolumeStreamPassthroughAtFullVolume(t *testing.T) {
	t.Parallel()

	source := &FakeMuteSource{samples: [][2]float64{{0.7, -0.3}}}
	stream := newVolumeStream(source, fullVolumeFactor())

	samples := make([][2]float64, 1)
	_, _ = stream.Stream(samples)

	assert.InDelta(t, 0.7, samples[0][0], 1e-9)
	assert.InDelta(t, -0.3, samples[0][1], 1e-9)
}

func TestVolumeStreamErrDelegates(t *testing.T) {
	t.Parallel()

	stream := newVolumeStream(&FakeMuteSource{}, fullVolumeFactor())

	assert.NoError(t, stream.Err())
}

func TestSetVolumeClampsAndReports(t *testing.T) {
	t.Parallel()

	player := &Player{}
	player.volumeFactor.Store(volumeFactorScale)

	player.SetVolume(150)
	assert.Equal(t, 100, player.Volume())

	player.SetVolume(-3)
	assert.Equal(t, 0, player.Volume())

	player.SetVolume(37)
	assert.Equal(t, 37, player.Volume())
	assert.Equal(t, int64(0.37*volumeFactorScale), player.volumeFactor.Load())
}

func TestVolumeDefaultPercent(t *testing.T) {
	t.Parallel()

	player := &Player{}
	player.storeVolumeFactor(defaultVolumePercent)

	assert.Equal(t, defaultVolumePercent, player.Volume())
	assert.Equal(t, int64(defaultVolumePercent)*volumeFactorScale/100, player.volumeFactor.Load())
}

func TestToggleMuteStoresAndRestores(t *testing.T) {
	t.Parallel()

	player := &Player{}
	player.storeVolumeFactor(defaultVolumePercent)

	assert.Equal(t, 0, player.ToggleMute())
	assert.Equal(t, 0, player.Volume())

	assert.Equal(t, defaultVolumePercent, player.ToggleMute())
	assert.Equal(t, defaultVolumePercent, player.Volume())
}

func TestToggleMuteRestoresPreMuteVolume(t *testing.T) {
	t.Parallel()

	player := &Player{}
	player.volumeFactor.Store(volumeFactorScale)

	player.SetVolume(30)

	assert.Equal(t, 0, player.ToggleMute())
	assert.Equal(t, 30, player.ToggleMute())
	assert.Equal(t, 30, player.Volume())
}

func TestToggleMuteAtZeroWithoutStoredVolume(t *testing.T) {
	t.Parallel()

	player := &Player{}
	player.volumeFactor.Store(volumeFactorScale)

	player.SetVolume(0)
	assert.Equal(t, defaultVolumePercent, player.ToggleMute())
}

func TestVolumeChangeReachesPlayingTrack(t *testing.T) {
	t.Parallel()

	factor := &atomic.Int64{}
	factor.Store(volumeFactorScale)

	source := &FakeMuteSource{samples: [][2]float64{{1.0, 1.0}}}
	stream := newVolumeStream(source, factor)

	factor.Store(volumeFactorScale / 2)
	samples := make([][2]float64, 1)
	_, _ = stream.Stream(samples)

	assert.InDelta(t, 0.5, samples[0][0], 1e-9)
}

func TestMutedVolumePersistsIntoNextTrack(t *testing.T) {
	t.Parallel()

	player := &Player{}
	player.volumeFactor.Store(volumeFactorScale)
	player.ToggleMute()

	stream := newVolumeStream(&FakeMuteSource{}, &player.volumeFactor)

	assert.Equal(t, int64(0), stream.factor.Load())
}

func TestRestoreVolumePreservesMuteLevel(t *testing.T) {
	t.Parallel()

	player := &Player{}

	player.RestoreVolume(0, 60)
	assert.Equal(t, 0, player.Volume())
	assert.Equal(t, 60, player.VolumeBeforeMute())
	assert.Equal(t, 60, player.ToggleMute(), "unmuting must restore the saved level")
	assert.Equal(t, 60, player.Volume())
}

func TestRestoreVolumeClearsMuteLevelWhenAudible(t *testing.T) {
	t.Parallel()

	player := &Player{}

	player.RestoreVolume(40, 60)
	assert.Equal(t, 40, player.Volume())
	assert.Equal(t, 0, player.VolumeBeforeMute(), "an audible volume must not keep a mute level")

	player.RestoreVolume(-10, 250)
	assert.Equal(t, 0, player.Volume())
	assert.Equal(t, 100, player.VolumeBeforeMute(), "restored volumes must clamp")
}

func TestVolumeSetOnTerminatedPlayer(t *testing.T) {
	t.Parallel()

	player := terminatedPlayer(nil)

	player.SetVolume(50)

	assert.Equal(t, 50, player.Volume())
	assert.Equal(t, int64(volumeFactorScale/2), player.volumeFactor.Load())
}

var _ beep.Streamer = (*volumeStream)(nil)

var _ beep.Streamer = (*FakeMuteSource)(nil)
