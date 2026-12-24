package musicbrainzapi

import "sync/atomic"

// LookupProgress is the live progress of a MusicBrainz lookup across its primary and fallback providers.
type LookupProgress struct {
	attempt atomic.Int64 // the 1-based attempt currently running, or zero before the lookup starts.
	total   int          // the maximum number of attempts both providers may make.
}

// NewLookupProgress returns a LookupProgress for a lookup allowed maxAttempts per provider.
func NewLookupProgress(maxAttempts int) *LookupProgress {
	return &LookupProgress{total: maxAttempts * 2}
}

// SetAttempt records the 1-based attempt currently running.
func (progress *LookupProgress) SetAttempt(attempt int) {
	progress.attempt.Store(int64(attempt))
}

// Attempt returns the 1-based attempt currently running, or zero before the lookup starts.
func (progress *LookupProgress) Attempt() int {
	return int(progress.attempt.Load())
}

// Total returns the maximum number of attempts the lookup may make.
func (progress *LookupProgress) Total() int {
	return progress.total
}
