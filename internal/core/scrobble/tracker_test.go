package scrobble

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTracker returns an empty tracker, the app layer owns auth.
func newTracker() *Tracker {
	return &Tracker{}
}

// taggedTrack builds a fully tagged track of the given length.
func taggedTrack(durationSeconds int) ScrobbleTrack {
	return ScrobbleTrack{Artist: "artist", Title: "title", Duration: durationSeconds}
}

func TestTrackStartedStampsTimestamp(t *testing.T) {
	t.Parallel()

	startedAt := time.Unix(1000, 0).UTC()
	tracker := newTracker()

	displaced, shouldScrobble := tracker.Start("/a.flac", taggedTrack(200), 0, startedAt)

	assert.False(t, shouldScrobble, "the first track displaces nothing")
	assert.Equal(t, ScrobbleTrack{}, displaced)
	assert.Equal(t, "/a.flac", tracker.filePath)
	assert.Equal(t, startedAt, tracker.startedAt)
}

func TestTrackStartedScrobblesDisplacedPastThreshold(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, time.Unix(1000, 0).UTC())

	displaced, shouldScrobble := tracker.Start(
		"/b.flac",
		taggedTrack(200),
		100*time.Second,
		time.Unix(1100, 0).UTC(),
	)

	require.True(t, shouldScrobble, "a displaced track past its threshold must scrobble")
	assert.Equal(t, "title", displaced.Title, "the displaced track carries its metadata")
	assert.Equal(
		t,
		time.Unix(1000, 0).UTC(),
		displaced.Timestamp,
		"the displaced timestamp is the one stamped at begin",
	)
	assert.Equal(t, "/b.flac", tracker.filePath, "the new track becomes the timed one")
}

func TestTrackStartedBelowThresholdDisplacesSilently(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, time.Unix(1000, 0).UTC())

	_, shouldScrobble := tracker.Start("/b.flac", taggedTrack(200), 59*time.Second, time.Unix(1100, 0).UTC())

	assert.False(t, shouldScrobble, "a displaced track below its threshold scrobbles nothing")
	assert.Equal(t, "/b.flac", tracker.filePath, "the new track still becomes the timed one")
}

func TestTrackStartedSamePathKeepsTimer(t *testing.T) {
	t.Parallel()

	startedAt := time.Unix(1000, 0).UTC()
	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, startedAt)

	displaced, shouldScrobble := tracker.Start(
		"/a.flac",
		taggedTrack(200),
		100*time.Second,
		time.Unix(1100, 0).UTC(),
	)

	assert.False(t, shouldScrobble, "resuming the same track must not scrobble")
	assert.Equal(t, ScrobbleTrack{}, displaced)

	track, shouldScrobble := tracker.Stop(100 * time.Second)
	require.True(t, shouldScrobble, "the resumed track still scrobbles on stop")
	assert.Equal(t, startedAt, track.Timestamp, "the timer must survive a resume")
}

func TestTrackStoppedConsumesListenedTime(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, time.Unix(1000, 0).UTC())

	track, shouldScrobble := tracker.Stop(100 * time.Second)

	require.True(t, shouldScrobble, "a stopped track past its threshold must scrobble")
	assert.Equal(t, "artist", track.Artist)
	assert.Empty(t, tracker.filePath, "the timer must clear after stopping")
}

func TestTrackStoppedBelowThresholdClearsTimer(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, time.Unix(1000, 0).UTC())

	_, shouldScrobble := tracker.Stop(59 * time.Second)

	assert.False(t, shouldScrobble)
	assert.Empty(t, tracker.filePath, "the timer must clear even when nothing scrobbles")
}

func TestTrackEndedUsesFullDuration(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, time.Unix(1000, 0).UTC())

	track, shouldScrobble := tracker.End()

	require.True(t, shouldScrobble, "a natural end scrobbles on the track's own duration")
	assert.Equal(t, 200, track.Duration)
	assert.Empty(t, tracker.filePath, "the timer must clear after ending")
}

func TestTrackEndedUnknownDurationStaysBelowThreshold(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(0), 0, time.Unix(1000, 0).UTC())

	_, shouldScrobble := tracker.End()

	assert.False(t, shouldScrobble, "an unknown duration ends at zero listened seconds")
}

func TestTrackStartedRefusesUntaggedTrack(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", ScrobbleTrack{Duration: 200}, 0, time.Unix(1000, 0).UTC())

	assert.Empty(t, tracker.filePath, "a track missing artist or title is never armed")

	_, shouldScrobble := tracker.Stop(100 * time.Second)
	assert.False(t, shouldScrobble, "an untagged track never scrobbles")
}

func TestTrackStartedUntaggedStillDisplacesTagged(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, time.Unix(1000, 0).UTC())

	displaced, shouldScrobble := tracker.Start(
		"/b.flac",
		ScrobbleTrack{Duration: 200},
		100*time.Second,
		time.Unix(1100, 0).UTC(),
	)

	require.True(t, shouldScrobble, "the displaced tagged track must still scrobble")
	assert.Equal(t, "title", displaced.Title, "the displaced track carries its metadata")
	assert.Empty(t, tracker.filePath, "the untagged track does not become the timed one")
}

func TestTrackConsumeWithoutTimerIsNoop(t *testing.T) {
	t.Parallel()

	tracker := newTracker()

	_, shouldScrobble := tracker.Stop(100 * time.Second)

	assert.False(t, shouldScrobble)
}

func TestResetClearsTimer(t *testing.T) {
	t.Parallel()

	tracker := newTracker()
	tracker.Start("/a.flac", taggedTrack(200), 0, time.Unix(1000, 0).UTC())

	tracker.Reset()

	assert.Empty(t, tracker.filePath, "a reset must clear the timed path")
	assert.True(t, tracker.startedAt.IsZero(), "a reset must clear the start stamp")

	_, shouldScrobble := tracker.Stop(100 * time.Second)
	assert.False(t, shouldScrobble, "a reset timer scrobbles nothing")
}
