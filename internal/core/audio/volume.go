package audio

import (
	"sync/atomic"

	"github.com/gopxl/beep/v2"
)

// defaultVolumePercent is the volume a player starts with.
const defaultVolumePercent = 50

// volumeFactorScale is the fixed point scale of the volume factor. The factor is the percent scaled to millionths (50 means 50_000).
const volumeFactorScale = 1_000_000

// volumeStream wraps a track's stream and multiplies every sample by the player's volume factor.
type volumeStream struct {
	source beep.Streamer // the stream below the volume, usually a resampler over the track's decoder.
	factor *atomic.Int64 // the player's volume factor, shared with the player.
}

// newVolumeStream wraps source with the volume scaling, reading the given factor.
func newVolumeStream(source beep.Streamer, volumeFactor *atomic.Int64) *volumeStream {
	return &volumeStream{source: source, factor: volumeFactor}
}

// Stream pulls samples from the source, then scales the pulled ones by the volume factor.
func (stream *volumeStream) Stream(samples [][2]float64) (int, bool) {
	n, ok := stream.source.Stream(samples)

	factor := float64(stream.factor.Load()) / volumeFactorScale
	if factor != 1 {
		for index := 0; index < n; index++ {
			samples[index][0] *= factor
			samples[index][1] *= factor
		}
	}

	return n, ok
}

// Err delegates to the wrapped source.
func (stream *volumeStream) Err() error {
	return stream.source.Err()
}

// SetVolume sets the volume from [0, 100] percent level.
func (player *Player) SetVolume(percent int) {
	player.volumeBeforeMute.Store(0)
	player.storeVolumeFactor(percent)
}

// Volume returns the volume from [0, 100] percent level.
func (player *Player) Volume() int {
	return int((player.volumeFactor.Load()*100 + volumeFactorScale/2) / volumeFactorScale)
}

// VolumeBeforeMute returns the volume percent a later unmute restores, or 0 when the player is not muted.
func (player *Player) VolumeBeforeMute() int {
	return int(player.volumeBeforeMute.Load())
}

// RestoreVolume sets the volume percent and the level a later unmute restores, both clamped into [0, 100].
func (player *Player) RestoreVolume(percent int, unmutePercent int) {
	player.storeVolumeFactor(percent)

	if player.Volume() == 0 && unmutePercent > 0 {
		player.volumeBeforeMute.Store(int64(clampVolumePercent(unmutePercent)))
		return
	}

	player.volumeBeforeMute.Store(0)
}

// ToggleMute quiets the playback if the volume is larger than zero, or goes back to volumeBeforeMute if volume is equal to zero.
func (player *Player) ToggleMute() int {
	if player.Volume() == 0 {
		restored := int(player.volumeBeforeMute.Swap(0))
		if restored == 0 {
			restored = defaultVolumePercent
		}

		player.storeVolumeFactor(restored)
		return restored
	}

	player.volumeBeforeMute.Store(int64(player.Volume()))
	player.storeVolumeFactor(0)

	return 0
}

// storeVolumeFactor clamps the percent into [0, 100] and stores its factor in millionths.
func (player *Player) storeVolumeFactor(percent int) {
	player.volumeFactor.Store(int64(float64(clampVolumePercent(percent)) / 100 * volumeFactorScale))
}

// clampVolumePercent clamps a volume percent into [0, 100].
func clampVolumePercent(percent int) int {
	if percent < 0 {
		return 0
	}

	if percent > 100 {
		return 100
	}

	return percent
}
