package scrobble

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

// ScrobbleTrack is the track metadata a scrobble carries. Artist, Title, and Timestamp are required by last.fm.
type ScrobbleTrack struct {
	Artist      string
	Title       string
	Album       string
	TrackNumber string
	Duration    int
	Timestamp   time.Time
}

// scrobbleResponse is the track.scrobble JSON payload.
type scrobbleResponse struct {
	Error   int    `json:"error"`
	Message string `json:"message"`
}

// MeetsScrobbleThreshold reports whether a play should be scrobbled.
// - the track must be longer than 30 seconds.
// - play must reach half the track's duration or 1 minute, whichever comes first.
//
// TODO: Last.fm asks for 4 minutes, while I very much dislike that, so we will see how it goes... If anything, set 4min.
func MeetsScrobbleThreshold(elapsed time.Duration, durationSeconds int) bool {
	if durationSeconds <= 0 {
		return elapsed >= minScrobbleDuration
	}

	if durationSeconds <= int(minScrobbleDuration.Seconds()) {
		return false
	}

	return elapsed >= min(time.Duration(durationSeconds/2)*time.Second, scrobblePlayCap)
}

// Scrobble reports a completed track-play to last.fm.
//
// Reference: https://www.last.fm/api/show/track.scrobble
//
// TODO: a failed scrobble is currently dropped after a single request. The API docs recommends a persistent local cache
// of unsubmitted scrobbles, retried on the transient API errors (11 service offline, 16 service unavailable), sent before
// new scrobbles and in batches of up to 50.
func (client *Client) Scrobble(scrobbleContext context.Context, track ScrobbleTrack) error {
	sessionKey := client.SessionKey()
	if sessionKey == "" {
		return fmt.Errorf("[scrobble:Scrobble] %w", ErrInvalidSessionKey)
	}

	params := map[string]string{
		"sk":        sessionKey,
		"artist":    track.Artist,
		"track":     track.Title,
		"timestamp": strconv.FormatInt(track.Timestamp.Unix(), 10),
	}
	if track.Album != "" {
		params["album"] = track.Album
	}
	if track.TrackNumber != "" && track.TrackNumber != "0" {
		params["trackNumber"] = track.TrackNumber
	}
	if track.Duration > 0 {
		params["duration"] = strconv.Itoa(track.Duration)
	}

	responseBody, err := client.signedPost(scrobbleContext, "track.scrobble", params)
	if err != nil {
		return err
	}

	var scrobbleResponsePayload scrobbleResponse
	if err = decodeResponse(responseBody, &scrobbleResponsePayload); err != nil {
		return err
	}
	if scrobbleResponsePayload.Error != 0 {
		return apiErrorFor("Scrobble", scrobbleResponsePayload.Error, scrobbleResponsePayload.Message)
	}

	return nil
}
