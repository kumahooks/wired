package scrobble

import "time"

// The application's last.fm API credentials.
// You might be reading this and thinking "DUDE YOUR API KEYS ARE EXPOSED!111", but there's literally no way around this.
// I could in theory pin sharedSecret to a personal API and get the user to hit it for the signature. Why would it matter?
// Too much overhead that way. If this app's last.fm client is ever abused I will then think about it.
const (
	apiKey       = "e01f413219f878a6c4e4752f58835407"
	sharedSecret = "55718003d78a62826c23cbfc3307769a"
)

// defaultAPIBaseURL is the last.fm web service the requests are sent to.
const defaultAPIBaseURL = "https://ws.audioscrobbler.com/2.0/"

// authURLBase is the last.fm page the user authorizes an authentication token at.
const authURLBase = "https://www.last.fm/api/auth/"

// httpClientTimeout is the limit for every request the client makes.
const httpClientTimeout = 5 * time.Second

// sessionPollInterval is the default delay between auth.getSession attempts while the user authorizes the token in the browser.
const sessionPollInterval = 2 * time.Second

// sessionPollTimeout is the default duration PollSession waits for the user to authorize the token before giving up.
const sessionPollTimeout = 2 * time.Minute

// minScrobbleDuration is the shortest track last.fm accepts a scrobble for.
const minScrobbleDuration = 30 * time.Second

// scrobblePlayCap is the playtime past which a track is scrobbled regardless of its duration.
const scrobblePlayCap = 1 * time.Minute

// maxResponseBytes bounds how much of an API response is read.
const maxResponseBytes = 1 << 20

// userAgent identifies the application on every request, as the API docs ask for.
const userAgent = "wire_d"

// Vault namespace the last.fm session key and account username are persisted at.
const (
	StorageService    = "wire_d"
	StorageSessionKey = "lastfm_session"
	StorageUsername   = "lastfm_username"
)
