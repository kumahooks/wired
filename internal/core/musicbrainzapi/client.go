// Package musicbrainzapi implements the MusicBrainz API surface the metatag editing flow uses.
package musicbrainzapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"wired/internal/core/logging"
)

// Client talks to the MusicBrainz web service and its optional mirror.
type Client struct {
	mutex sync.RWMutex

	mirror         *backend
	mirrorURL      string
	mirrorToken    string
	musicBrainz    *backend
	musicBrainzURL string
	logger         *logging.Logger
}

// backend is one MusicBrainz-compatible API endpoint with its own transport, rate limit, and retry policy.
type backend struct {
	logger *logging.Logger

	progressiveSearch bool

	baseURL         string
	headers         http.Header
	httpClient      *http.Client
	requestInterval time.Duration
	retryBackoff    time.Duration

	mutex         sync.Mutex
	lastRequestAt time.Time
}

// New returns an unconfigured Client. Call Configure before Lookup.
//
// Reference: https://musicbrainz.org/doc/MusicBrainz_API
func New(logger *logging.Logger) *Client {
	return &Client{logger: logger}
}

// newBackend constructs a backend with the standard HTTP timeout and retry backoff.
func newBackend(baseURL string, interval time.Duration, headers http.Header) *backend {
	return &backend{
		baseURL: baseURL,
		headers: headers,
		httpClient: &http.Client{
			Timeout: httpClientTimeout,
		},
		requestInterval: interval,
		retryBackoff:    retryBackoff,
	}
}

// Configure sets the MusicBrainz endpoint and optional mirror. An empty mirror token or mirror URL disables the mirror.
func (client *Client) Configure(musicBrainzURL string, mirrorURL string, mirrorToken string) {
	musicBrainzURL = strings.TrimSpace(musicBrainzURL)
	mirrorURL = strings.TrimSpace(mirrorURL)
	mirrorToken = strings.TrimSpace(mirrorToken)

	client.mutex.Lock()
	defer client.mutex.Unlock()

	if musicBrainzURL == client.musicBrainzURL && mirrorURL == client.mirrorURL && mirrorToken == client.mirrorToken {
		return
	}

	client.musicBrainzURL = musicBrainzURL
	client.mirrorURL = mirrorURL
	client.mirrorToken = mirrorToken

	musicBrainzHeaders := make(http.Header)
	musicBrainzHeaders.Set("User-Agent", userAgent)
	musicBrainz := newBackend(musicBrainzURL, requestInterval, musicBrainzHeaders)
	musicBrainz.logger = client.logger
	client.musicBrainz = musicBrainz

	if mirrorToken == "" || mirrorURL == "" {
		client.mirror = nil
		return
	}

	headers := make(http.Header)
	headers.Set("User-Agent", userAgent)
	headers.Set(mirrorAuthHeader, mirrorToken)
	mirror := newBackend(mirrorURL, mirrorRequestInterval, headers)
	mirror.logger = client.logger
	mirror.progressiveSearch = true
	client.mirror = mirror
}

// providers returns the currently configured mirror and MusicBrainz backends.
func (client *Client) providers() (*backend, *backend) {
	client.mutex.RLock()
	defer client.mutex.RUnlock()

	return client.mirror, client.musicBrainz
}

// get performs an API GET and returns the raw response body.
func (backend *backend) get(requestContext context.Context, path string, params url.Values) ([]byte, error) {
	if err := requestContext.Err(); err != nil {
		return nil, err
	}

	requestURL, err := url.Parse(strings.TrimSuffix(backend.baseURL, "/") + "/" + path)
	if err != nil {
		return nil, err
	}

	query := requestURL.Query()
	for name, values := range params {
		for _, value := range values {
			query.Add(name, value)
		}
	}
	query.Set("fmt", "json")
	requestURL.RawQuery = query.Encode()

	if err = backend.reserveRequestSlot(requestContext); err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(
		requestContext,
		http.MethodGet,
		requestURL.String(),
		nil,
	)
	if err != nil {
		return nil, err
	}
	for name, values := range backend.headers {
		for _, value := range values {
			request.Header.Add(name, value)
		}
	}

	return backend.doRequest(request)
}

// reserveRequestSlot waits until the rate limit allows another request and records its reserved slot.
func (backend *backend) reserveRequestSlot(requestContext context.Context) error {
	if err := requestContext.Err(); err != nil {
		return err
	}

	backend.mutex.Lock()
	previousRequestAt := backend.lastRequestAt
	reservedAt := time.Now()
	if !previousRequestAt.IsZero() {
		earliestRequestAt := previousRequestAt.Add(backend.requestInterval)
		if earliestRequestAt.After(reservedAt) {
			reservedAt = earliestRequestAt
		}
	}

	backend.lastRequestAt = reservedAt
	backend.mutex.Unlock()

	wait := time.Until(reservedAt)
	if wait <= 0 {
		return requestContext.Err()
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-requestContext.Done():
		backend.mutex.Lock()
		if backend.lastRequestAt.Equal(reservedAt) {
			backend.lastRequestAt = previousRequestAt
		}
		backend.mutex.Unlock()

		return requestContext.Err()
	case <-timer.C:
		return requestContext.Err()
	}
}

// waitForRetry waits for the retry backoff or returns early when the request context is canceled.
func waitForRetry(requestContext context.Context, backoff time.Duration) error {
	timer := time.NewTimer(backoff)
	defer timer.Stop()

	select {
	case <-requestContext.Done():
		return requestContext.Err()
	case <-timer.C:
		return nil
	}
}

// doRequest sends the given request and returns the raw response body, bounded by maxResponseBytes.
func (backend *backend) doRequest(request *http.Request) ([]byte, error) {
	response, err := backend.httpClient.Do(request)
	if err != nil {
		backend.logRequest(request, 0, err.Error(), true)
		return nil, &retryableError{err: err}
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorResponseBytes))
		backend.logRequest(request, len(responseBody), response.Status, true)
		return nil, ErrNoMatch
	}
	if response.StatusCode == http.StatusServiceUnavailable || response.StatusCode == http.StatusTooManyRequests {
		responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxErrorResponseBytes))
		if err != nil {
			backend.logRequest(request, 0, err.Error(), true)
			return nil, &retryableError{err: err}
		}

		bodyText := sanitizeResponseBody(responseBody)
		backend.logRequest(request, len(responseBody), response.Status, true)
		return nil, &UnavailableError{Status: response.Status, Body: bodyText}
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorResponseBytes))
		backend.logRequest(request, len(responseBody), response.Status, true)
		return nil, fmt.Errorf("[musicbrainzapi:doRequest] GET %s failed with status %s", request.URL, response.Status)
	}

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		backend.logRequest(request, 0, err.Error(), true)
		return nil, &retryableError{err: err}
	}

	backend.logRequest(request, len(responseBody), response.Status, false)
	return responseBody, nil
}

// logRequest records one HTTP request with its response body size and result.
func (backend *backend) logRequest(request *http.Request, responseBytes int, result string, failed bool) {
	if backend.logger == nil {
		return
	}

	level := logging.LevelInfo
	if failed {
		level = logging.LevelWarning
	}

	backend.logger.Append(level, fmt.Sprintf(
		"[musicbrainzapi:Request] %s %s body_size=%d result=%s",
		request.Method,
		request.URL.String(),
		responseBytes,
		result,
	))
}

// sanitizeResponseBody folds a bounded error body into a single line without control characters.
func sanitizeResponseBody(responseBody []byte) string {
	sanitized := strings.Map(func(character rune) rune {
		if unicode.IsControl(character) {
			return ' '
		}

		return character
	}, string(responseBody))

	return strings.Join(strings.Fields(sanitized), " ")
}

// decodeResponse unmarshals a MusicBrainz JSON body into the given target.
func decodeResponse(responseBody []byte, target any) error {
	if err := json.Unmarshal(responseBody, target); err != nil {
		return &retryableError{err: err}
	}

	return nil
}
