package scrobble

import "time"

// Tracker times the track currently playing against the scrobble rules.
type Tracker struct {
	filePath  string        // the path being timed, empty when nothing is.
	track     ScrobbleTrack // the resolved metadata of the timed track.
	startedAt time.Time     // when the timed track started.
}

// Start records the track that just started as the one being timed, stamping it with startedAt. It returns the displaced
// track to scrobble when the swap came from a different timed path and the listened time crossed the threshold.
func (tracker *Tracker) Start(
	filePath string,
	track ScrobbleTrack,
	playedSeconds time.Duration,
	startedAt time.Time,
) (ScrobbleTrack, bool) {
	return tracker.begin(filePath, track, playedSeconds, startedAt)
}

// Stop consumes the timed track on its listened time, for a track the user stopped before it ended.
func (tracker *Tracker) Stop(playedSeconds time.Duration) (ScrobbleTrack, bool) {
	return tracker.consume(playedSeconds, false)
}

// End consumes the timed track on its own full duration, for a track that reached its natural end.
func (tracker *Tracker) End() (ScrobbleTrack, bool) {
	return tracker.consume(0, true)
}

// Reset clears the timer, for when playback stops or the client is no longer authenticated.
func (tracker *Tracker) Reset() {
	tracker.filePath = ""
	tracker.track = ScrobbleTrack{}
	tracker.startedAt = time.Time{}
}

// begin starts timing a track and returns the displaced play when the swap came from a different timed path. A call for
// the already-timed path is a resume, so the timer survives untouched.
func (tracker *Tracker) begin(
	filePath string,
	track ScrobbleTrack,
	playedSeconds time.Duration,
	now time.Time,
) (ScrobbleTrack, bool) {
	if filePath == tracker.filePath {
		return ScrobbleTrack{}, false
	}

	displaced, shouldScrobble := tracker.consume(playedSeconds, false)

	if track.Artist == "" || track.Title == "" {
		return displaced, shouldScrobble
	}

	tracker.filePath = filePath
	tracker.track = track
	tracker.startedAt = now

	return displaced, shouldScrobble
}

// consume clears the timer and returns the timed track to scrobble. A natural end uses the track's own duration as the
// listened time, otherwise the given seconds are used. It reports false when the timed track cannot scrobble.
func (tracker *Tracker) consume(playedSeconds time.Duration, naturalEnd bool) (ScrobbleTrack, bool) {
	if tracker.filePath == "" {
		return ScrobbleTrack{}, false
	}

	track := tracker.track
	track.Timestamp = tracker.startedAt

	tracker.Reset()

	if naturalEnd {
		playedSeconds = time.Duration(track.Duration) * time.Second
	}

	if !MeetsScrobbleThreshold(playedSeconds, track.Duration) {
		return ScrobbleTrack{}, false
	}

	return track, true
}
