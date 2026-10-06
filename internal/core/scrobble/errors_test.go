package scrobble

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestApiErrorForTokenNotAuthorized(t *testing.T) {
	t.Parallel()

	err := apiErrorFor("getSession", apiErrorTokenNotAuthorized, "not authorized")
	assert.ErrorIs(t, err, ErrTokenNotAuthorized)
}

func TestApiErrorForTokenExpired(t *testing.T) {
	t.Parallel()

	err := apiErrorFor("getSession", apiErrorTokenExpired, "expired")

	assert.NotErrorIs(t, err, ErrTokenNotAuthorized)
	assert.Contains(t, err.Error(), "expired")
	assert.Contains(t, err.Error(), "start authentication again")
}

func TestApiErrorForAuthenticationFailed(t *testing.T) {
	t.Parallel()

	err := apiErrorFor("GetToken", apiErrorAuthenticationFailed, "nope")

	assert.NotErrorIs(t, err, ErrTokenNotAuthorized)
	assert.Contains(t, err.Error(), "authentication failed")
}

func TestApiErrorForInvalidSessionKey(t *testing.T) {
	t.Parallel()

	err := apiErrorFor("UpdateNowPlaying", apiErrorInvalidSessionKey, "invalid session key")

	assert.ErrorIs(t, err, ErrInvalidSessionKey)
}

func TestApiErrorForGenericCode(t *testing.T) {
	t.Parallel()

	err := apiErrorFor("GetToken", 8, "operation failed")

	assert.Contains(t, err.Error(), "api error 8")
	assert.Contains(t, err.Error(), "operation failed")
}

func TestIsTokenNotAuthorized(t *testing.T) {
	t.Parallel()

	assert.True(t, isTokenNotAuthorized(apiErrorFor("getSession", apiErrorTokenNotAuthorized, "")))
	assert.False(t, isTokenNotAuthorized(apiErrorFor("getSession", apiErrorTokenExpired, "")))
}
