// Package scrobble implements the last.fm API surface the scrobbling feature uses.
package scrobble

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Client talks to the last.fm web service.
type Client struct {
	mutex sync.RWMutex

	baseURL    string
	httpClient *http.Client

	sessionKey       string
	username         string
	isAuthenticating bool

	sessionPollInterval time.Duration
	sessionPollTimeout  time.Duration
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
		sessionPollInterval: sessionPollInterval,
		sessionPollTimeout:  sessionPollTimeout,
	}
}

// IsAuthenticated reports whether the client currently holds a session key.
func (client *Client) IsAuthenticated() bool {
	client.mutex.RLock()
	defer client.mutex.RUnlock()

	return client.sessionKey != ""
}

// IsAuthenticating reports whether the client is currently authenticating or not.
func (client *Client) IsAuthenticating() bool {
	client.mutex.RLock()
	defer client.mutex.RUnlock()

	return client.isAuthenticating
}

// SetAuthenticatingStatus stores the given authenticating status.
func (client *Client) SetAuthenticatingStatus(status bool) {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	client.isAuthenticating = status
}

// SessionKey returns the current session key, empty when the client is not authenticated.
func (client *Client) SessionKey() string {
	client.mutex.RLock()
	defer client.mutex.RUnlock()

	return client.sessionKey
}

// Username returns the authenticated account's username, empty when unknown.
func (client *Client) Username() string {
	client.mutex.RLock()
	defer client.mutex.RUnlock()

	return client.username
}

// SetSession stores the given session key and account username.
func (client *Client) SetSession(sessionKey string, username string) {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	client.sessionKey = sessionKey
	client.username = username
}

// ClearSession drops the stored session key and username.
func (client *Client) ClearSession() {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	client.sessionKey = ""
	client.username = ""
}

// AuthorizeURL builds the last.fm authorization page URL the user opens to grant the app access to the token.
//
// Reference: https://www.last.fm/api/desktopauth
func (client *Client) AuthorizeURL(token string) string {
	authorizeURL, err := url.Parse(authURLBase)
	if err != nil {
		return authURLBase
	}

	query := authorizeURL.Query()
	query.Set("api_key", apiKey)
	query.Set("token", token)
	authorizeURL.RawQuery = query.Encode()

	return authorizeURL.String()
}

// GetToken fetches `auth.gettoken` for an API account token.
//
// Errors:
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
	responseBody, err := client.signedGet(authContext, "auth.gettoken", map[string]string{})
	if err != nil {
		return "", err
	}

	var tokenResponse getTokenResponse
	if err = decodeResponse(responseBody, &tokenResponse); err != nil {
		return "", err
	}
	if tokenResponse.Error != 0 {
		return "", apiErrorFor("GetToken", tokenResponse.Error, tokenResponse.Message)
	}

	return tokenResponse.Token, nil
}

// PollSession retries auth.getSession until the user authorizes the token, the token expires, the poll times out, the
// context is cancelled, or another error surfaces.
func (client *Client) PollSession(authContext context.Context, token string) (string, string, error) {
	pollContext, cancelPoll := context.WithTimeout(authContext, client.sessionPollTimeout)
	defer cancelPoll()

	for {
		sessionKey, username, err := client.getSession(pollContext, token)
		if err == nil {
			return sessionKey, username, nil
		}

		if !isTokenNotAuthorized(err) {
			return "", "", err
		}

		select {
		case <-pollContext.Done():
			return "", "", fmt.Errorf("[scrobble:PollSession] poll: %w", pollContext.Err())
		case <-time.After(client.sessionPollInterval):
		}
	}
}

// getSession fetches `auth.getsession` for the authorized token, returning the session key and account username.
//
// Errors:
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
// 14: This token has not been authorized
// 15: This token has expired
// 16: There was a temporary error processing your request. Please try again
// 26: Suspended API key - Access for your account has been suspended, please contact Last.fm
// 29: Rate limit exceeded - Your IP has made too many requests in a short period
//
// Reference: https://www.last.fm/api/show/auth.getSession
func (client *Client) getSession(authContext context.Context, token string) (string, string, error) {
	responseBody, err := client.signedGet(authContext, "auth.getsession", map[string]string{"token": token})
	if err != nil {
		return "", "", err
	}

	var sessionResponse getSessionResponse
	if err = decodeResponse(responseBody, &sessionResponse); err != nil {
		return "", "", err
	}
	if sessionResponse.Error != 0 {
		return "", "", apiErrorFor("getSession", sessionResponse.Error, sessionResponse.Message)
	}

	return sessionResponse.Session.Key, sessionResponse.Session.Name, nil
}
