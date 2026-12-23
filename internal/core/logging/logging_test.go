package logging

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppendStoresEntriesInOrder(t *testing.T) {
	t.Parallel()

	logger := New()
	before := time.Now()
	logger.Append(LevelInfo, "", "first")
	logger.Append(LevelWarning, "config:Load", "second")
	after := time.Now()

	entries := logger.Logs()
	require.Len(t, entries, 2)

	assert.Equal(t, uint64(0), entries[0].Sequence)
	assert.Equal(t, LevelInfo, entries[0].Level)
	assert.Equal(t, "", entries[0].Origin)
	assert.Equal(t, "first", entries[0].Message)
	assert.False(t, entries[0].Timestamp.Before(before))
	assert.False(t, entries[0].Timestamp.After(after))

	assert.Equal(t, uint64(1), entries[1].Sequence)
	assert.Equal(t, LevelWarning, entries[1].Level)
	assert.Equal(t, "config:Load", entries[1].Origin)
	assert.Equal(t, "second", entries[1].Message)

	oldest, next := logger.Bounds()
	assert.Equal(t, uint64(0), oldest)
	assert.Equal(t, uint64(2), next)
}

func TestAppendEvictsOldestEntriesWhenFull(t *testing.T) {
	t.Parallel()

	logger := New()
	for index := range maxLogs + 3 {
		logger.Append(LevelInfo, "", fmt.Sprintf("entry-%d", index))
	}

	entries := logger.Logs()
	require.Len(t, entries, maxLogs)
	assert.Equal(t, uint64(3), entries[0].Sequence)
	assert.Equal(t, "entry-3", entries[0].Message)
	assert.Equal(t, uint64(maxLogs+2), entries[len(entries)-1].Sequence)
	assert.Equal(t, fmt.Sprintf("entry-%d", maxLogs+2), entries[len(entries)-1].Message)

	oldest, next := logger.Bounds()
	assert.Equal(t, uint64(3), oldest)
	assert.Equal(t, uint64(maxLogs+3), next)
}

func TestEntriesFromClampsStartAndLimit(t *testing.T) {
	t.Parallel()

	logger := New()
	for index := range maxLogs + 3 {
		logger.Append(LevelInfo, "", fmt.Sprintf("entry-%d", index))
	}

	entries := logger.LogsFrom(0, 2)
	require.Len(t, entries, 2)
	assert.Equal(t, "entry-3", entries[0].Message)
	assert.Equal(t, "entry-4", entries[1].Message)

	entries = logger.LogsFrom(5, 4)
	require.Len(t, entries, 4)
	assert.Equal(t, "entry-5", entries[0].Message)
	assert.Equal(t, "entry-8", entries[3].Message)

	entries = logger.LogsFrom(5, maxLogs)
	require.Len(t, entries, maxLogs-2)
	assert.Equal(t, "entry-5", entries[0].Message)
	assert.Equal(t, fmt.Sprintf("entry-%d", maxLogs+2), entries[len(entries)-1].Message)

	assert.Nil(t, logger.LogsFrom(maxLogs+3, 1))
	assert.Nil(t, logger.LogsFrom(0, 0))
}

func TestTailReturnsNewestEntries(t *testing.T) {
	t.Parallel()

	logger := New()
	for index := range maxLogs + 3 {
		logger.Append(LevelInfo, "", fmt.Sprintf("entry-%d", index))
	}

	entries := logger.Tail(3)
	require.Len(t, entries, 3)
	assert.Equal(t, fmt.Sprintf("entry-%d", maxLogs), entries[0].Message)
	assert.Equal(t, fmt.Sprintf("entry-%d", maxLogs+2), entries[2].Message)

	assert.Nil(t, logger.Tail(0))
	assert.Empty(t, New().Tail(1))
}

func TestEntriesReturnsCopy(t *testing.T) {
	t.Parallel()

	logger := New()
	logger.Append(LevelInfo, "", "original")

	entries := logger.Logs()
	require.Len(t, entries, 1)
	entries[0].Message = "mutated"

	assert.Equal(t, "original", logger.Logs()[0].Message)
}

func TestLoggerConcurrentAccess(t *testing.T) {
	t.Parallel()

	logger := New()
	done := make(chan struct{})

	go func() {
		defer close(done)
		for index := range maxLogs {
			logger.Append(LevelInfo, "", fmt.Sprintf("entry-%d", index))
		}
	}()

	for range 100 {
		_ = logger.Logs()
		_, _ = logger.Bounds()
		_ = logger.Tail(5)
		_ = logger.LogsFrom(0, 5)
	}

	<-done
	assert.Len(t, logger.Logs(), maxLogs)
}
