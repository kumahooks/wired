package scrobble

import (
	"context"
	"fmt"
	"strconv"
)

// NowPlayingTrack is the track metadata a now-playing notification carries. Artist and Title are required by last.fm.
type NowPlayingTrack struct {
	Artist      string
	Title       string
	Album       string
	TrackNumber string
	Duration    int
}

// nowPlayingResponse is the track.updateNowPlaying JSON payload, which reports failure through the error fields.
type nowPlayingResponse struct {
	Error   int    `json:"error"`
	Message string `json:"message"`
}

// UpdateNowPlaying tells last.fm the user started listening to the given track.
//
// Reference: https://www.last.fm/api/show/track.updateNowPlaying
func (client *Client) UpdateNowPlaying(nowPlayingContext context.Context, track NowPlayingTrack) error {
	sessionKey := client.SessionKey()
	if sessionKey == "" {
		return fmt.Errorf("[scrobble:UpdateNowPlaying] %w", ErrInvalidSessionKey)
	}

	params := map[string]string{
		"sk":     sessionKey,
		"artist": track.Artist,
		"track":  track.Title,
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

	responseBody, err := client.signedPost(nowPlayingContext, "track.updateNowPlaying", params)
	if err != nil {
		return err
	}

	var nowPlayingResponsePayload nowPlayingResponse
	if err = decodeResponse(responseBody, &nowPlayingResponsePayload); err != nil {
		return err
	}
	if nowPlayingResponsePayload.Error != 0 {
		return apiErrorFor("UpdateNowPlaying", nowPlayingResponsePayload.Error, nowPlayingResponsePayload.Message)
	}

	return nil
}
