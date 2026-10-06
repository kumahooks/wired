package scrobble

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestClient points a Client at a test server.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := New()
	client.baseURL = server.URL
	client.httpClient = server.Client()

	return client
}

// jsonHandler serves a fixed body for every request.
func jsonHandler(body string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(body))
	}
}

func TestNewDefaults(t *testing.T) {
	t.Parallel()

	client := New()

	assert.Equal(t, defaultAPIBaseURL, client.baseURL)
	require.NotNil(t, client.httpClient)
	assert.Equal(t, sessionPollInterval, client.sessionPollInterval)
	assert.Equal(t, sessionPollTimeout, client.sessionPollTimeout)
	assert.False(t, client.IsAuthenticated())
	assert.False(t, client.IsAuthenticating())
}

func TestSessionAccessors(t *testing.T) {
	t.Parallel()

	client := New()
	client.SetSession("key123", "listener")

	assert.True(t, client.IsAuthenticated())
	assert.Equal(t, "key123", client.SessionKey())
	assert.Equal(t, "listener", client.Username())

	client.ClearSession()
	assert.False(t, client.IsAuthenticated())
	assert.Empty(t, client.SessionKey())
	assert.Empty(t, client.Username())
}

func TestAuthenticatingStatusAccessors(t *testing.T) {
	t.Parallel()

	client := New()

	assert.False(t, client.IsAuthenticating())

	client.SetAuthenticatingStatus(true)
	assert.True(t, client.IsAuthenticating())

	client.SetAuthenticatingStatus(false)
	assert.False(t, client.IsAuthenticating())
}

func TestAuthorizeURL(t *testing.T) {
	t.Parallel()

	client := New()
	authorizeURL := client.AuthorizeURL("token123")

	assert.Contains(t, authorizeURL, authURLBase)
	assert.Contains(t, authorizeURL, "api_key="+apiKey)
	assert.Contains(t, authorizeURL, "token=token123")
}

func TestGetTokenParsesToken(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"token":"token123"}`))
	token, err := client.GetToken(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "token123", token)
}

func TestGetTokenMapsAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":10,"message":"invalid api key"}`))
	_, err := client.GetToken(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "api error 10")
	assert.Contains(t, err.Error(), "invalid api key")
}

func TestPollSessionImmediateSuccess(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"session":{"name":"listener","key":"key123"}}`))
	sessionKey, username, err := client.PollSession(context.Background(), "token123")

	require.NoError(t, err)
	assert.Equal(t, "key123", sessionKey)
	assert.Equal(t, "listener", username)
}

func TestPollSessionRetriesUntilAuthorized(t *testing.T) {
	t.Parallel()

	var attempts atomic.Int32
	client := newTestClient(t, func(writer http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			_, _ = writer.Write([]byte(`{"error":14,"message":"unauthorized token"}`))
			return
		}

		_, _ = writer.Write([]byte(`{"session":{"name":"listener","key":"key123"}}`))
	})

	client.sessionPollInterval = time.Millisecond
	client.sessionPollTimeout = time.Second

	sessionKey, username, err := client.PollSession(context.Background(), "token123")

	require.NoError(t, err)
	assert.Equal(t, "key123", sessionKey)
	assert.Equal(t, "listener", username)
	assert.GreaterOrEqual(t, attempts.Load(), int32(2))
}

func TestPollSessionTimesOut(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":14,"message":"unauthorized token"}`))
	client.sessionPollInterval = time.Millisecond
	client.sessionPollTimeout = 5 * time.Millisecond

	_, _, err := client.PollSession(context.Background(), "token123")

	require.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestPollSessionReturnsNonRetryableError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":4,"message":"auth failed"}`))
	client.sessionPollInterval = time.Millisecond
	client.sessionPollTimeout = time.Second

	_, _, err := client.PollSession(context.Background(), "token123")

	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrTokenNotAuthorized)
	assert.Contains(t, err.Error(), "authentication failed")
}

func TestPollSessionCancelledContext(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, jsonHandler(`{"error":14,"message":"unauthorized token"}`))

	cancelContext, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := client.PollSession(cancelContext, "token123")

	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}
