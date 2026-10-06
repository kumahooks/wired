package scrobble

import (
	"errors"
	"fmt"
)

// ErrTokenNotAuthorized is returned when auth.getSession reports the token has not been authorized by the user yet. It
// is the signal PollSession retries on.
var ErrTokenNotAuthorized = errors.New("token not authorized")

// ErrInvalidSessionKey is returned when the stored session key is empty or a write method rejects it.
var ErrInvalidSessionKey = errors.New("invalid session key")

// last.fm API error codes used for branching.
const (
	apiErrorAuthenticationFailed = 4
	apiErrorInvalidSessionKey    = 9
	apiErrorTokenNotAuthorized   = 14
	apiErrorTokenExpired         = 15
)

// apiErrorFor maps a last.fm API error code to a wrapped error carrying the API message.
func apiErrorFor(funcName string, code int, message string) error {
	if code == apiErrorTokenNotAuthorized {
		return fmt.Errorf("[scrobble:%s] %w", funcName, ErrTokenNotAuthorized)
	}

	if code == apiErrorInvalidSessionKey {
		return fmt.Errorf("[scrobble:%s] %w, reauthenticate: %s", funcName, ErrInvalidSessionKey, message)
	}

	if code == apiErrorTokenExpired {
		return fmt.Errorf("[scrobble:%s] token expired, start authentication again: %s", funcName, message)
	}

	if code == apiErrorAuthenticationFailed {
		return fmt.Errorf("[scrobble:%s] authentication failed: %s", funcName, message)
	}

	return fmt.Errorf("[scrobble:%s] api error %d: %s", funcName, code, message)
}

// isTokenNotAuthorized reports whether the error is the not-yet-authorized token sentinel.
func isTokenNotAuthorized(err error) bool {
	return errors.Is(err, ErrTokenNotAuthorized)
}
