package vault

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	keyring "github.com/zalando/go-keyring"
)

func TestProbeReadyOnEmptyStore(t *testing.T) {
	keyring.MockInit()

	store := New()
	require.NoError(t, store.Probe(context.Background(), false))

	assert.Equal(t, StateReady, store.State())
}

func TestProbeAcceptsNotFoundAsHealthy(t *testing.T) {
	keyring.MockInitWithError(keyring.ErrNotFound)

	store := New()
	require.NoError(t, store.Probe(context.Background(), false))

	assert.Equal(t, StateReady, store.State())
}

func TestProbeFailureLatchesUnavailable(t *testing.T) {
	sentinel := errors.New("keyring down")
	keyring.MockInitWithError(sentinel)

	store := New()
	err := store.Probe(context.Background(), false)

	require.Error(t, err)
	assert.ErrorIs(t, err, sentinel)
	assert.Equal(t, StateUnavailable, store.State())

	_, getErr := store.Get("service", "key")
	assert.ErrorIs(t, getErr, sentinel)
}

func TestGetSetDeleteRoundTrip(t *testing.T) {
	keyring.MockInit()

	store := New()
	require.NoError(t, store.Probe(context.Background(), false))

	require.NoError(t, store.Set("service", "key", "value"))

	value, err := store.Get("service", "key")
	require.NoError(t, err)
	assert.Equal(t, "value", value)

	require.NoError(t, store.Delete("service", "key"))

	_, err = store.Get("service", "key")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestSetOverwritesPreviousValue(t *testing.T) {
	keyring.MockInit()

	store := New()
	require.NoError(t, store.Probe(context.Background(), false))

	require.NoError(t, store.Set("service", "key", "first"))
	require.NoError(t, store.Set("service", "key", "second"))

	value, err := store.Get("service", "key")
	require.NoError(t, err)
	assert.Equal(t, "second", value)
}

func TestGetMissingIsErrNotFound(t *testing.T) {
	keyring.MockInit()

	store := New()
	require.NoError(t, store.Probe(context.Background(), false))

	_, err := store.Get("service", "absent")

	assert.ErrorIs(t, err, ErrNotFound)
}

func TestDeleteMissingIsNotAnError(t *testing.T) {
	keyring.MockInit()

	store := New()
	require.NoError(t, store.Probe(context.Background(), false))

	assert.NoError(t, store.Delete("service", "absent"))
}

func TestOperationsBeforeProbeAreUnavailable(t *testing.T) {
	keyring.MockInit()

	store := New()

	_, getErr := store.Get("service", "key")
	assert.ErrorIs(t, getErr, ErrUnavailable)

	assert.ErrorIs(t, store.Set("service", "key", "value"), ErrUnavailable)
	assert.ErrorIs(t, store.Delete("service", "key"), ErrUnavailable)
}

func TestUnavailableLatchSurvivesRepeatedCalls(t *testing.T) {
	sentinel := errors.New("keyring down")
	keyring.MockInitWithError(sentinel)

	store := New()
	require.Error(t, store.Probe(context.Background(), false))

	for range 3 {
		_, err := store.Get("service", "key")
		assert.ErrorIs(t, err, sentinel)
		assert.Equal(t, StateUnavailable, store.State())
	}
}

func TestProbeFailureFallsBackWhenEnabled(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	keyring.MockInitWithError(errors.New("keyring down"))

	store := New()
	require.NoError(t, store.Probe(context.Background(), true))

	assert.Equal(t, StateFallback, store.State())
	assert.True(t, store.State().IsOperational())
}
