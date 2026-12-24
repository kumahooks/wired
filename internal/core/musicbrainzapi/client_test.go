package musicbrainzapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestBackend points a provider at a test server with no rate limit or retry delay.
func newTestBackend(t *testing.T, handler http.HandlerFunc) *backend {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	headers := make(http.Header)
	headers.Set("User-Agent", userAgent)
	provider := newBackend(server.URL, 0, headers)
	provider.httpClient = server.Client()
	provider.retryBackoff = 0

	return provider
}

// newTestClient points the MusicBrainz endpoint of a Client at a test server with no rate limit or retry delay.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	client := New(nil)
	client.musicBrainz = newTestBackend(t, handler)

	return client
}

// jsonHandler serves a fixed body for every request.
func jsonHandler(body string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(body))
	}
}

// statusHandler responds with the given status and body.
func statusHandler(status int, body string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(body))
	}
}

// roundTripperFunc adapts a function to http.RoundTripper.
type roundTripperFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls the wrapped function.
func (roundTrip roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

func TestConfigure(t *testing.T) {
	t.Parallel()

	client := New(nil)
	require.Nil(t, client.mirror)
	require.Nil(t, client.musicBrainz)

	musicBrainzURL := "https://musicbrainz.example/ws/2/"
	mirrorURL := "https://mirror.example/ws/2/"

	client.Configure(musicBrainzURL, mirrorURL, "test-token")

	require.NotNil(t, client.musicBrainz)
	assert.Equal(t, musicBrainzURL, client.musicBrainz.baseURL)
	require.NotNil(t, client.musicBrainz.httpClient)
	assert.Equal(t, httpClientTimeout, client.musicBrainz.httpClient.Timeout)
	assert.Equal(t, requestInterval, client.musicBrainz.requestInterval)
	assert.Equal(t, retryBackoff, client.musicBrainz.retryBackoff)
	assert.Empty(t, client.musicBrainz.headers.Get(mirrorAuthHeader))

	mirror := client.mirror
	require.NotNil(t, mirror)
	assert.Equal(t, mirrorURL, mirror.baseURL)
	assert.Equal(t, mirrorRequestInterval, mirror.requestInterval)
	assert.Equal(t, userAgent, mirror.headers.Get("User-Agent"))
	assert.Equal(t, "test-token", mirror.headers.Get(mirrorAuthHeader))

	client.Configure(musicBrainzURL, mirrorURL, "test-token")
	unchangedMirror, _ := client.providers()
	assert.Same(t, mirror, unchangedMirror)

	client.Configure(musicBrainzURL, mirrorURL, "   ")
	require.Nil(t, client.mirror)

	client.Configure(musicBrainzURL, mirrorURL, "test-token")
	require.NotNil(t, client.mirror)
	client.Configure(musicBrainzURL, "", "test-token")
	require.Nil(t, client.mirror)
}

func TestGetBuildsRequest(t *testing.T) {
	t.Parallel()

	client := newTestBackend(t, func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodGet, request.Method)
		assert.Equal(t, "/recording/rec-1", request.URL.Path)
		assert.Equal(t, userAgent, request.Header.Get("User-Agent"))
		assert.Equal(t, "json", request.URL.Query().Get("fmt"))
		assert.Equal(t, "artist-credits releases", request.URL.Query().Get("inc"))
		_, _ = writer.Write([]byte(`{"id":"rec-1"}`))
	})

	params := url.Values{}
	params.Set("inc", "artist-credits releases")

	body, err := client.get(context.Background(), "recording/rec-1", params)

	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"rec-1"}`, string(body))
}

func TestGetMapsStatuses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		status        int
		body          string
		wantNoMatch   bool
		wantUnavail   bool
		wantSubstring string
	}{
		{
			name:        "not found maps to no match",
			status:      http.StatusNotFound,
			body:        "missing",
			wantNoMatch: true,
		},
		{
			name:          "service unavailable maps to unavailable",
			status:        http.StatusServiceUnavailable,
			body:          "busy",
			wantUnavail:   true,
			wantSubstring: "503",
		},
		{
			name:          "too many requests maps to unavailable",
			status:        http.StatusTooManyRequests,
			body:          "slow down",
			wantUnavail:   true,
			wantSubstring: "429",
		},
		{
			name:          "other status maps to generic error",
			status:        http.StatusBadRequest,
			body:          "bad request",
			wantSubstring: "400",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			client := newTestBackend(t, statusHandler(test.status, test.body))

			_, err := client.get(context.Background(), "recording/rec-1", nil)
			require.Error(t, err)

			if test.wantNoMatch {
				assert.ErrorIs(t, err, ErrNoMatch)
			} else {
				assert.NotErrorIs(t, err, ErrNoMatch)
			}

			if test.wantUnavail {
				assert.ErrorIs(t, err, ErrUnavailable)

				var unavailableError *UnavailableError
				require.ErrorAs(t, err, &unavailableError)

				wantStatus := fmt.Sprintf("%d %s", test.status, http.StatusText(test.status))
				assert.Equal(t, wantStatus, unavailableError.Status)
			} else {
				assert.NotErrorIs(t, err, ErrUnavailable)
			}

			if test.wantSubstring != "" {
				assert.Contains(t, err.Error(), test.wantSubstring)
			}
		})
	}
}

func TestUnavailableErrorSanitizesAndBoundsBody(t *testing.T) {
	t.Parallel()

	t.Run("control characters collapse into single line", func(t *testing.T) {
		t.Parallel()

		client := newTestBackend(t, statusHandler(http.StatusServiceUnavailable, "line1\n\tline2\r\x00\x01"))

		_, err := client.get(context.Background(), "recording/rec-1", nil)

		var unavailableError *UnavailableError
		require.ErrorAs(t, err, &unavailableError)
		assert.Equal(t, "line1 line2", unavailableError.Body)
	})

	t.Run("body stays bounded", func(t *testing.T) {
		t.Parallel()

		client := newTestBackend(
			t,
			statusHandler(http.StatusServiceUnavailable, strings.Repeat("a", maxErrorResponseBytes*2)),
		)

		_, err := client.get(context.Background(), "recording/rec-1", nil)

		var unavailableError *UnavailableError
		require.ErrorAs(t, err, &unavailableError)
		assert.LessOrEqual(t, len(unavailableError.Body), maxErrorResponseBytes)
	})
}

func TestGetCancelledContext(t *testing.T) {
	t.Parallel()

	var called atomic.Bool
	client := newTestBackend(t, func(writer http.ResponseWriter, _ *http.Request) {
		called.Store(true)
		writer.WriteHeader(http.StatusOK)
	})

	requestContext, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.get(requestContext, "recording/rec-1", nil)

	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, called.Load(), "a canceled context must not send a request")
}

func TestDecodeResponseMalformedJSONIsRetryable(t *testing.T) {
	t.Parallel()

	var target map[string]any
	err := decodeResponse([]byte(`{"broken":`), &target)

	require.Error(t, err)
	var retryable *retryableError
	assert.ErrorAs(t, err, &retryable)
}

func TestDoRequestTransportFailureIsRetryable(t *testing.T) {
	t.Parallel()

	transportFailure := errors.New("connection refused")
	client := New(nil)
	client.Configure("http://example.invalid", "", "")
	client.musicBrainz.httpClient = &http.Client{
		Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, transportFailure
		}),
	}

	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.invalid", nil)
	require.NoError(t, err)

	_, err = client.musicBrainz.doRequest(request)

	require.Error(t, err)
	assert.ErrorIs(t, err, transportFailure)
	var retryable *retryableError
	assert.ErrorAs(t, err, &retryable)
}

func TestReserveRequestSlotCancelledDuringWaitRestoresLastRequestAt(t *testing.T) {
	t.Parallel()

	client := New(nil)
	client.Configure("http://example.invalid", "", "")
	client.musicBrainz.requestInterval = time.Hour
	previousRequestAt := time.Now()
	client.musicBrainz.lastRequestAt = previousRequestAt

	requestContext, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	err := client.musicBrainz.reserveRequestSlot(requestContext)

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Equal(t, previousRequestAt, client.musicBrainz.lastRequestAt)
}

func TestReserveRequestSlotCancelledWaitPreservesNewerReservation(t *testing.T) {
	t.Parallel()

	client := New(nil)
	client.Configure("http://example.invalid", "", "")
	client.musicBrainz.requestInterval = time.Hour
	previousRequestAt := time.Now()
	client.musicBrainz.lastRequestAt = previousRequestAt

	readLastRequestAt := func() time.Time {
		client.musicBrainz.mutex.Lock()
		defer client.musicBrainz.mutex.Unlock()

		return client.musicBrainz.lastRequestAt
	}

	firstContext, firstCancel := context.WithCancel(context.Background())
	defer firstCancel()
	firstResult := make(chan error, 1)
	go func() {
		firstResult <- client.musicBrainz.reserveRequestSlot(firstContext)
	}()
	require.Eventually(
		t,
		func() bool { return readLastRequestAt().After(previousRequestAt) },
		time.Second,
		time.Millisecond,
	)
	firstReservedAt := readLastRequestAt()

	secondContext, secondCancel := context.WithCancel(context.Background())
	defer secondCancel()
	secondResult := make(chan error, 1)
	go func() {
		secondResult <- client.musicBrainz.reserveRequestSlot(secondContext)
	}()
	require.Eventually(
		t,
		func() bool { return readLastRequestAt().After(firstReservedAt) },
		time.Second,
		time.Millisecond,
	)
	secondReservedAt := readLastRequestAt()

	firstCancel()
	require.ErrorIs(t, <-firstResult, context.Canceled)
	assert.Equal(t, secondReservedAt, readLastRequestAt())

	secondCancel()
	require.ErrorIs(t, <-secondResult, context.Canceled)
}

func TestWaitForRetry(t *testing.T) {
	t.Parallel()

	t.Run("returns after backoff", func(t *testing.T) {
		t.Parallel()

		assert.NoError(t, waitForRetry(context.Background(), time.Millisecond))
	})

	t.Run("returns early when canceled", func(t *testing.T) {
		t.Parallel()

		requestContext, cancel := context.WithCancel(context.Background())
		cancel()

		assert.ErrorIs(t, waitForRetry(requestContext, time.Hour), context.Canceled)
	})
}
