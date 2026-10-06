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
	StateReady                    // the probe succeeded, reads and writes are allowed.
	StateUnavailable              // the probe failed, the store is dead for the process lifetime.
)

// Store reads and writes secret string values under a service/key namespace, backed by the operating system's secret store.
type Store struct {
	mu    sync.Mutex
	state State
	err   error
}

// New returns a Store backed by the operating system's secret store. The store starts unprobed: call Probe to find out
// whether the secret store answers.
func New() *Store {
	return &Store{state: StateProbing}
}

// State reports the store's current readiness.
func (store *Store) State() State {
	store.mu.Lock()
	defer store.mu.Unlock()

	return store.state
}

// Probe checks that the secret store answers. On success the store moves to StateReady, while on any failure it latches
// StateUnavailable so no later call ever touches the secret store again.
//
// TODO: go-keyring exposes no context, so a probe against a hung secret store cannot be cancelled. On timeout the probe
// goroutine leaks for the process lifetime.
// TODO: if a keyring is unavailable, what fallback is best?
func (store *Store) Probe(probeContext context.Context) error {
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

	store.mu.Lock()
	defer store.mu.Unlock()

	if probeErr != nil {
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
	if err := store.ensureReady(); err != nil {
		return "", fmt.Errorf("[vault:Get] %s/%s: %w", service, key, err)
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
	if err := store.ensureReady(); err != nil {
		return fmt.Errorf("[vault:Set] %s/%s: %w", service, key, err)
	}

	if err := keyring.Set(service, key, value); err != nil {
		return fmt.Errorf("[vault:Set] %s/%s: %w", service, key, err)
	}

	return nil
}

// Delete removes the secret stored under the service and key. A missing secret is not an error.
func (store *Store) Delete(service string, key string) error {
	if err := store.ensureReady(); err != nil {
		return fmt.Errorf("[vault:Delete] %s/%s: %w", service, key, err)
	}

	err := keyring.Delete(service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("[vault:Delete] %s/%s: %w", service, key, err)
	}

	return nil
}

// ensureReady reports whether the store may touch the secret store.
func (store *Store) ensureReady() error {
	store.mu.Lock()
	defer store.mu.Unlock()

	if store.state != StateReady {
		if store.err != nil {
			return store.err
		}

		return ErrUnavailable
	}

	return nil
}
