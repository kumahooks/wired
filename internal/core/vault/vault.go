// Package vault reads and writes secret string values backed by the operating system's secret store.
package vault

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	keyring "github.com/zalando/go-keyring"
)

// ErrNotFound is returned by Get when the requested secret does not exist.
var ErrNotFound = errors.New("secret not found")

// ErrUnavailable is returned by Get, Set, and Delete while the secret store has not answered its probe, or failed it.
var ErrUnavailable = errors.New("secret store unavailable")

// State is the secret store's readiness, decided by its probe.
type State uint8

const (
	StateProbing     State = iota // the probe has not answered yet.
	StateReady                    // the probe succeeded, reads and writes go through the operating system's secret store.
	StateFallback                 // the probe failed and the encrypted fallback file is used instead.
	StateUnavailable              // the probe failed and there is no fallback, so the store is dead for the process lifetime.
)

// IsOperational reports whether the store can serve reads and writes, either through the secret store or its fallback.
func (state State) IsOperational() bool {
	return state == StateReady || state == StateFallback
}

// Store reads and writes secret string values under a service/key namespace, backed by the operating system's secret store.
type Store struct {
	mutex     sync.Mutex // guards state and err.
	fileMutex sync.Mutex // serializes fallback file reads and writes.
	state     State
	err       error
}

// New returns a Store backed by the operating system's secret store. The store starts unprobed: call Probe to find out
// whether the secret store answers.
func New() *Store {
	return &Store{state: StateProbing}
}

// State reports the store's current readiness.
func (store *Store) State() State {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	return store.state
}

// Probe checks that the secret store answers. On success the store moves to StateReady. On failure, when fallbackEnabled
// is true the store latches StateFallback and the encrypted fallback file serves later reads and writes, while with the
// fallback off it latches StateUnavailable so no later call ever touches the secret store again.
//
// TODO: go-keyring exposes no context, so a probe against a hung secret store cannot be cancelled. On timeout the probe
// goroutine leaks for the process lifetime. Is there even anything to do regarding this...
func (store *Store) Probe(probeContext context.Context, fallbackEnabled bool) error {
	result := make(chan error, 1)
	go func() {
		_, err := keyring.Get(probeService, probeKey)
		if err == nil || errors.Is(err, keyring.ErrNotFound) {
			result <- nil
			return
		}

		result <- fmt.Errorf("[vault:Probe] probe secret store: %w", err)
	}()

	var probeErr error
	select {
	case probeErr = <-result:
	case <-probeContext.Done():
		probeErr = fmt.Errorf("[vault:Probe] probe context: %w", probeContext.Err())
	case <-time.After(probeTimeout):
		probeErr = fmt.Errorf("[vault:Probe] secret store did not answer within %s", probeTimeout)
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	if probeErr != nil {
		if fallbackEnabled {
			store.state = StateFallback
			store.err = nil

			return nil
		}

		store.state = StateUnavailable
		store.err = probeErr

		return probeErr
	}

	store.state = StateReady
	store.err = nil

	return nil
}

// Get returns the secret stored under the given service and key, or ErrNotFound when it does not exist.
func (store *Store) Get(service string, key string) (string, error) {
	state, err := store.ensureReady()
	if err != nil {
		return "", fmt.Errorf("[vault:Get] %s/%s: %w", service, key, err)
	}

	if state == StateFallback {
		value, err := store.getFallback(service, key)
		if err != nil {
			return "", fmt.Errorf("[vault:Get] %s/%s: %w", service, key, err)
		}

		return value, nil
	}

	value, err := keyring.Get(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", fmt.Errorf("[vault:Get] %s/%s: %w", service, key, ErrNotFound)
	}
	if err != nil {
		return "", fmt.Errorf("[vault:Get] %s/%s: %w", service, key, err)
	}

	return value, nil
}

// Set stores the given secret under the service and key, overwriting any previous value.
func (store *Store) Set(service string, key string, value string) error {
	state, err := store.ensureReady()
	if err != nil {
		return fmt.Errorf("[vault:Set] %s/%s: %w", service, key, err)
	}

	if state == StateFallback {
		if err := store.setFallback(service, key, value); err != nil {
			return fmt.Errorf("[vault:Set] %s/%s: %w", service, key, err)
		}

		return nil
	}

	if err := keyring.Set(service, key, value); err != nil {
		return fmt.Errorf("[vault:Set] %s/%s: %w", service, key, err)
	}

	return nil
}

// Delete removes the secret stored under the service and key. A missing secret is not an error.
func (store *Store) Delete(service string, key string) error {
	state, err := store.ensureReady()
	if err != nil {
		return fmt.Errorf("[vault:Delete] %s/%s: %w", service, key, err)
	}

	if state == StateFallback {
		if err := store.deleteFallback(service, key); err != nil {
			return fmt.Errorf("[vault:Delete] %s/%s: %w", service, key, err)
		}

		return nil
	}

	err = keyring.Delete(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("[vault:Delete] %s/%s: %w", service, key, err)
	}

	return nil
}

// ensureReady reports the store's operational state so callers can pick the secret store or the fallback.
func (store *Store) ensureReady() (State, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if !store.state.IsOperational() {
		if store.err != nil {
			return store.state, store.err
		}

		return store.state, ErrUnavailable
	}

	return store.state, nil
}
