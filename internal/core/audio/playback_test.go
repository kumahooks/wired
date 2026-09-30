package audio

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPauseValue(t *testing.T) {
	tests := map[string]struct {
		pause       bool
		expectedMpv string
	}{
		"pause requests yes":  {pause: true, expectedMpv: "yes"},
		"unpause requests no": {pause: false, expectedMpv: "no"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expectedMpv, pauseValue(test.pause))
		})
	}
}

func TestIpcErrorOrNil(t *testing.T) {
	tests := map[string]struct {
		mpvError    string
		expectError bool
	}{
		"success is nil":       {mpvError: "success", expectError: false},
		"empty is an error":    {mpvError: "", expectError: true},
		"mpv error is carried": {mpvError: "error loading file", expectError: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			err := ipcErrorOrNil(ipcMessage{Error: test.mpvError})

			if test.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), test.mpvError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestObserveEventDropsCache(t *testing.T) {
	tests := map[string]struct {
		event      string
		reason     string
		dropsCache bool
	}{
		"end file with eof drops the cache":   {event: "end-file", reason: "eof", dropsCache: true},
		"end file with error keeps the cache": {event: "end-file", reason: "error"},
		"end file with stop keeps the cache":  {event: "end-file", reason: "stop"},
		"end file without a reason keeps it":  {event: "end-file", dropsCache: false},
		"idle drops the cache":                {event: "idle", dropsCache: true},
		"unrelated events keep the cache":     {event: "pause"},
		"unknown events keep the cache":       {event: "something-custom"},
		"missing event field keeps the cache": {},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			player := &Player{playedPath: "/music/track.flac", isPaused: true}

			player.observeEvent(ipcMessage{Event: test.event, Reason: test.reason})

			if test.dropsCache {
				assert.Empty(t, player.playedPath, "playedPath should be forgotten")
				assert.False(t, player.isPaused, "isPaused should be reset")
			} else {
				assert.Equal(t, "/music/track.flac", player.playedPath, "playedPath should be kept")
				assert.True(t, player.isPaused, "isPaused should be kept")
			}
		})
	}
}

func TestTerminatedPlayerIsDeadOnArrival(t *testing.T) {
	cause := fmt.Errorf("spawn failed")
	player := terminatedPlayer(cause)

	require.NotNil(t, player)
	assert.ErrorIs(t, player.Err(), cause)

	isPaused, playErr := player.Play("/music/track.flac")
	assert.False(t, isPaused)
	require.Error(t, playErr)
	assert.ErrorIs(t, playErr, cause)
	assert.Contains(t, playErr.Error(), "player terminated")

	assert.NotPanics(t, player.Close, "Close on an already terminated player must not panic")
}

func TestClosingErrorWording(t *testing.T) {
	withCause := &Player{}
	withCause.setTerminatedErr(fmt.Errorf("probe failed"))

	err := withCause.closingError("[audio:Play]")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "player terminated")
	assert.Contains(t, err.Error(), "probe failed")

	withoutCause := &Player{}
	err = withoutCause.closingError("[audio:Play]")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "player is closed")
}

func TestZeroValuePlayerIsSafe(t *testing.T) {
	player := &Player{}

	assert.Error(t, player.Err(), "Err should report the uninitialized player")

	isPaused, err := player.Play("/music/track.flac")
	assert.False(t, isPaused)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	assert.NotPanics(t, player.Close, "Close on an uninitialized player must not panic")
}
