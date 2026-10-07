package audio

import (
	"sync/atomic"

	"github.com/gopxl/beep/v2"
)

// trackStream holds the track currently playing, one at a time. When nothing is playing it feeds the speaker silence, so
// the speaker never stops.
type trackStream struct {
	pipeline atomic.Pointer[trackPipeline] // pipeline is the track currently playing, resampled to the speaker's rate.
	ended    chan *trackPipeline           // ended receives the pipeline of a track that exhausted naturally.
}

// trackPipeline bundles the playing track's decoder, the resampler over it, and its path.
type trackPipeline struct {
	decoder    beep.StreamSeekCloser // the raw decoder, closed when the track is replaced or ends.
	streamer   beep.Streamer         // the playing stream, decoder plus resample.
	filePath   string                // which track this pipeline plays.
	sampleRate beep.SampleRate       // the decoder's own rate.
}

// newTrackStream builds an empty trackStream.
func newTrackStream(ended chan *trackPipeline) *trackStream {
	return &trackStream{ended: ended}
}

// loaded says whether a track is playing.
func (stream *trackStream) loaded() bool {
	return stream.pipeline.Load() != nil
}

// swap replaces the playing track and hands the old one back.
func (stream *trackStream) swap(pipeline *trackPipeline) *trackPipeline {
	return stream.pipeline.Swap(pipeline)
}

// Stream feeds the speaker's audio thread its samples. When the playing track ends it is cleared out and reported through
// ended, for the drain goroutine to close.
func (stream *trackStream) Stream(samples [][2]float64) (int, bool) {
	pipeline := stream.pipeline.Load()
	if pipeline == nil {
		clear(samples)
		return len(samples), true
	}

	totalWrittenFrames, hasMoreFrames := pipeline.streamer.Stream(samples)
	if totalWrittenFrames < len(samples) || !hasMoreFrames {
		if stream.pipeline.CompareAndSwap(pipeline, nil) {
			select {
			case stream.ended <- pipeline:
			default:
				_ = pipeline.decoder.Close()
			}
		}

		clear(samples[totalWrittenFrames:])
	}

	return len(samples), true
}

// Err is always nil: a bad track fails alone, through its ended report or its play reply.
func (stream *trackStream) Err() error { return nil }
