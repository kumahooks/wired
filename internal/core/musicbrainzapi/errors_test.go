package musicbrainzapi

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnavailableErrorFormatting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status string
		body   string
		want   string
	}{
		{
			name:   "with body",
			status: "503 Service Unavailable",
			body:   "busy",
			want:   "musicbrainz service unavailable with status 503 Service Unavailable: busy",
		},
		{
			name:   "without body",
			status: "429 Too Many Requests",
			body:   "",
			want:   "musicbrainz service unavailable with status 429 Too Many Requests",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			unavailableError := &UnavailableError{Status: test.status, Body: test.body}

			assert.Equal(t, test.want, unavailableError.Error())
		})
	}
}

func TestUnavailableErrorUnwrapsToErrUnavailable(t *testing.T) {
	t.Parallel()

	unavailableError := &UnavailableError{Status: "503 Service Unavailable"}

	assert.ErrorIs(t, unavailableError, ErrUnavailable)
}

func TestRetryableErrorErrorAndUnwrap(t *testing.T) {
	t.Parallel()

	wrapped := errors.New("decode failed")
	retryable := &retryableError{err: wrapped}

	require.Error(t, retryable)
	assert.Equal(t, wrapped.Error(), retryable.Error())
	assert.ErrorIs(t, retryable, wrapped)
}
