package appstate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newStatePath(t *testing.T) string {
	t.Helper()

	return filepath.Join(t.TempDir(), stateFileName)
}

func TestLoadMissingFileReturnsNil(t *testing.T) {
	t.Parallel()

	store := NewAt(newStatePath(t))

	state, err := store.Load()

	require.NoError(t, err)
	assert.Nil(t, state, "a missing state file must return a nil state")
}

func TestSaveThenLoadRoundTrips(t *testing.T) {
	t.Parallel()

	store := NewAt(newStatePath(t))
	want := State{
		Volume:           42,
		VolumeBeforeMute: 60,
		PlayMode:         "shuffle",
		RepeatMode:       "off",
		Queue:            []string{"/music/a.flac", "/music/b.flac"},
		PlayingPath:      "/music/a.flac",
		Playing:          true,
	}

	require.NoError(t, store.Save(1, want))

	got, err := store.Load()

	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, want, *got)
}

func TestLoadCorruptFileReturnsError(t *testing.T) {
	t.Parallel()

	statePath := newStatePath(t)
	require.NoError(t, os.WriteFile(statePath, []byte("not a state file"), stateFilePermission))

	store := NewAt(statePath)

	state, err := store.Load()

	require.Error(t, err)
	assert.Nil(t, state, "a corrupt state file must not restore a partial state")
}

func TestLoadDefaultsVolumeWhenAbsent(t *testing.T) {
	t.Parallel()

	statePath := newStatePath(t)
	require.NoError(t, os.WriteFile(statePath, []byte(`{"queue":["/music/a.flac"]}`), stateFilePermission))

	store := NewAt(statePath)

	state, err := store.Load()

	require.NoError(t, err)
	require.NotNil(t, state)
	assert.Equal(t, defaultStateVolume, state.Volume, "an absent volume must restore the default")
	assert.Equal(t, []string{"/music/a.flac"}, state.Queue)
}

func TestSaveDropsStaleRevision(t *testing.T) {
	t.Parallel()

	store := NewAt(newStatePath(t))

	require.NoError(t, store.Save(2, State{Volume: 20}))
	require.NoError(t, store.Save(1, State{Volume: 10}))

	state, err := store.Load()

	require.NoError(t, err)
	require.NotNil(t, state)
	assert.Equal(t, 20, state.Volume, "an older revision must not overwrite a newer one")
}

func TestCloseWritesFinalRevisionAndDropsLaterSaves(t *testing.T) {
	t.Parallel()

	store := NewAt(newStatePath(t))

	require.NoError(t, store.Save(1, State{Volume: 10}))
	require.NoError(t, store.Close(2, State{Volume: 20}))
	require.NoError(t, store.Save(3, State{Volume: 30}))

	state, err := store.Load()

	require.NoError(t, err)
	require.NotNil(t, state)
	assert.Equal(t, 20, state.Volume, "the final write must win and later saves must be dropped")
}

func TestCloseIsIdempotent(t *testing.T) {
	t.Parallel()

	store := NewAt(newStatePath(t))

	require.NoError(t, store.Close(1, State{Volume: 10}))
	require.NoError(t, store.Close(2, State{Volume: 20}))

	state, err := store.Load()

	require.NoError(t, err)
	require.NotNil(t, state)
	assert.Equal(t, 10, state.Volume, "a second Close must not overwrite the final state")
}

func TestSaveCreatesTheStateDirectory(t *testing.T) {
	t.Parallel()

	statePath := filepath.Join(t.TempDir(), "nested", "dir", stateFileName)
	store := NewAt(statePath)

	require.NoError(t, store.Save(1, State{Volume: 55}))

	_, err := os.Stat(statePath)
	require.NoError(t, err)
}

func TestDefaultPathUsesTheConfigDirectory(t *testing.T) {
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)

	store := New()
	require.NoError(t, store.Save(1, State{Volume: 55}))

	_, err := os.Stat(filepath.Join(configHome, "wire_d", stateFileName))
	require.NoError(t, err)
}
