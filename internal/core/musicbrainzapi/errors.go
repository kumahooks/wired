package musicbrainzapi

import (
	"errors"
	"fmt"
)

// ErrNoMatch is returned when MusicBrainz has no result for the requested track.
var ErrNoMatch = errors.New("no matching recording found")

// ErrAmbiguous is returned when MusicBrainz returns more than one plausible recording match.
var ErrAmbiguous = errors.New("ambiguous recording match")

// ErrUnavailable is returned when MusicBrainz throttles or declines requests with an unavailable status.
var ErrUnavailable = errors.New("musicbrainz service unavailable")

// UnavailableError carries the status and bounded response body of a throttled request.
type UnavailableError struct {
	Status string
	Body   string
}

// Error returns the unavailable status description with the response body when present.
func (unavailableError *UnavailableError) Error() string {
	if unavailableError.Body == "" {
		return fmt.Sprintf("musicbrainz service unavailable with status %s", unavailableError.Status)
	}

	return fmt.Sprintf(
		"musicbrainz service unavailable with status %s: %s",
		unavailableError.Status,
		unavailableError.Body,
	)
}

// Unwrap makes errors.Is match ErrUnavailable.
func (unavailableError *UnavailableError) Unwrap() error {
	return ErrUnavailable
}

// retryableError marks a transient transport or decode failure that a lookup may retry.
type retryableError struct {
	err error
}

// Error returns the wrapped failure's message.
func (retryableError *retryableError) Error() string {
	return retryableError.err.Error()
}

// Unwrap returns the wrapped failure so callers can inspect it.
func (retryableError *retryableError) Unwrap() error {
	return retryableError.err
}
