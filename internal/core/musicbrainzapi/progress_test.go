package musicbrainzapi

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLookupProgressDefaults(t *testing.T) {
	t.Parallel()

	progress := NewLookupProgress(5)

	assert.Zero(t, progress.Attempt())
	assert.Equal(t, 10, progress.Total())
}

func TestLookupProgressSetAttempt(t *testing.T) {
	t.Parallel()

	progress := NewLookupProgress(3)
	progress.SetAttempt(2)

	assert.Equal(t, 2, progress.Attempt())
	assert.Equal(t, 6, progress.Total())
}

func TestLookupProgressConcurrentWrites(t *testing.T) {
	t.Parallel()

	progress := NewLookupProgress(10)

	var waitGroup sync.WaitGroup
	for attempt := 1; attempt <= 10; attempt++ {
		waitGroup.Add(1)
		waitGroup.Go(func() {
			defer waitGroup.Done()

			progress.SetAttempt(attempt)
			assert.Positive(t, progress.Attempt())
		})
	}
	waitGroup.Wait()

	assert.Positive(t, progress.Attempt())
}
