// Package scrobble implements the last.fm API surface the scrobbling feature uses.
package scrobble

import (
	"context"
	"net/http"
	"time"
)

// The application's last.fm API credentials.
const (
	apiKey       = "e01f413219f878a6c4e4752f58835407"
	sharedSecret = "55718003d78a62826c23cbfc3307769a"
)

// defaultAPIBaseURL is the last.fm web service the requests are sent to.
const defaultAPIBaseURL = "https://ws.audioscrobbler.com/2.0/"

// httpClientTimeout is the limit for every request the client makes.
const httpClientTimeout = 5 * time.Second

// Client talks to the last.fm web service.
//
// TODO: these fields are unsynchronized. Might be important to use mutex eventually.
type Client struct {
	baseURL          string
	sessionKey       string
	isAuthenticating bool
	httpClient       *http.Client
}

// New returns a Client pointed at the last.fm web service, with an empty session.
//
// Reference: https://www.last.fm/api/intro
func New() *Client {
	return &Client{
		baseURL: defaultAPIBaseURL,
		httpClient: &http.Client{
			Timeout: httpClientTimeout,
		},
	}
}

// IsAuthenticated reports whether the client currently holds a session key.
func (client *Client) IsAuthenticated() bool {
	return client.sessionKey != ""
}

// IsAuthenticating reports whether the client is currently authenticating or not.
func (client *Client) IsAuthenticating() bool {
	return client.isAuthenticating
}

// SetAuthenticatingStatus stores the given authenticating status.
func (client *Client) SetAuthenticatingStatus(status bool) {
	client.isAuthenticating = status
}

// SetSession stores the given session key.
func (client *Client) SetSession(sessionKey string) {
	client.sessionKey = sessionKey
}

// ClearSession drops the stored session key.
func (client *Client) ClearSession() {
	client.sessionKey = ""
}

// GetToken fetches `auth.gettoken` for an API account token.
//
// Example:
// - /2.0/?method=auth.gettoken&api_key=YOUR_API_KEY&format=json
// - /2.0/?method=auth.gettoken&api_key=YOUR_API_KEY
//
// Errors:
// 8: There was an error granting the request token. Please try again later
// 2: Invalid service - This service does not exist
// 3: Invalid Method - No method with that name in this package
// 4: Authentication Failed - You do not have permissions to access the service
// 5: Invalid format - This service doesn't exist in that format
// 6: Invalid parameters - Your request is missing a required parameter
// 7: Invalid resource specified
// 8: Operation failed - Something else went wrong
// 9: Invalid session key - Please re-authenticate
// 10: Invalid API key - You must be granted a valid key by last.fm
// 11: Service Offline - This service is temporarily offline. Try again later.
// 13: Invalid method signature supplied
// 16: There was a temporary error processing your request. Please try again
// 26: Suspended API key - Access for your account has been suspended, please contact Last.fm
// 29: Rate limit exceeded - Your IP has made too many requests in a short period
//
// Reference: https://www.last.fm/api/show/auth.getToken
func (client *Client) GetToken(authContext context.Context) (string, error) {
	// TODO: finish the last.fm api wiring
	select {
	case <-time.After(3 * time.Second):
		return "TODO: token", nil
	case <-authContext.Done():
		return "", authContext.Err()
	}
}
