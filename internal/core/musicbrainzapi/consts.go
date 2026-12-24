package musicbrainzapi

import "time"

// MusicBrainz web service constants.
const (
	userAgent             = "wire_d/0.1 (https://github.com/kumahooks/wired)" // identifies the application on every request.
	httpClientTimeout     = 5 * time.Second                                   // the limit for every request the client makes.
	requestInterval       = 1100 * time.Millisecond                           // the minimum delay between MusicBrainz request starts.
	retryBackoff          = 2 * time.Second                                   // how long a failed lookup waits before its next attempt.
	mirrorAuthHeader      = "owo"                                             // the mirror authentication header.
	mirrorRequestInterval = 50 * time.Millisecond                             // the minimum delay between mirror request starts.

	maxResponseBytes      = 1 << 20 // bounds how much of an API response is read.
	maxErrorResponseBytes = 1024    // bounds how much of an unavailable response body is kept in the error.

	searchLimit       = 5  // how many recording matches the search asks for.
	minAutoMatchScore = 90 // the minimum score the top match needs to be selected without asking the user.
	minAutoMatchLead  = 10 // the minimum score difference between the top match and the next match to select it automatically.
)

// MusicBrainz metadata property names read from and written to audio files.
const (
	musicBrainzTrackID   = "MUSICBRAINZ_TRACKID"
	musicBrainzAlbumID   = "MUSICBRAINZ_ALBUMID"
	musicBrainzReleaseID = "MUSICBRAINZ_RELEASEID"
)
