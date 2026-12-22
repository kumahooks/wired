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
)

// Client talks to the MusicBrainz web service.
type Client struct {
	mutex sync.Mutex

	baseURL         string
	httpClient      *http.Client
	requestInterval time.Duration
	retryBackoff    time.Duration
	lastRequestAt   time.Time
}

// New returns a Client pointed at the MusicBrainz web service.
//
// Reference: https://musicbrainz.org/doc/MusicBrainz_API
func New() *Client {
	return &Client{
		baseURL: defaultAPIBaseURL,
		httpClient: &http.Client{
			Timeout: httpClientTimeout,
		},
		requestInterval: requestInterval,
		retryBackoff:    retryBackoff,
	}
}

// get performs a MusicBrainz API GET and returns the raw response body.
func (client *Client) get(requestContext context.Context, path string, params url.Values) ([]byte, error) {
	if err := requestContext.Err(); err != nil {
		return nil, err
	}

	requestURL, err := url.Parse(strings.TrimSuffix(client.baseURL, "/") + "/" + path)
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

	if err = client.reserveRequestSlot(requestContext); err != nil {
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
	request.Header.Set("User-Agent", userAgent)

	return client.doRequest(request)
}

// reserveRequestSlot waits until the rate limit allows another request and records its reserved slot.
func (client *Client) reserveRequestSlot(requestContext context.Context) error {
	if err := requestContext.Err(); err != nil {
		return err
	}

	client.mutex.Lock()
	reservedAt := time.Now()
	if !client.lastRequestAt.IsZero() {
		earliestRequestAt := client.lastRequestAt.Add(client.requestInterval)
		if earliestRequestAt.After(reservedAt) {
			reservedAt = earliestRequestAt
		}
	}
	client.lastRequestAt = reservedAt
	client.mutex.Unlock()

	wait := time.Until(reservedAt)
	if wait <= 0 {
		return requestContext.Err()
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-requestContext.Done():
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
func (client *Client) doRequest(request *http.Request) ([]byte, error) {
	response, err := client.httpClient.Do(request)
	if err != nil {
		return nil, &retryableError{err: err}
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return nil, ErrNoMatch
	}
	if response.StatusCode == http.StatusServiceUnavailable || response.StatusCode == http.StatusTooManyRequests {
		responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxErrorResponseBytes))
		if err != nil {
			return nil, &retryableError{err: err}
		}

		bodyText := sanitizeResponseBody(responseBody)
		return nil, &UnavailableError{Status: response.Status, Body: bodyText}
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("musicbrainz request failed with status %s", response.Status)
	}

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return nil, &retryableError{err: err}
	}

	return responseBody, nil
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
