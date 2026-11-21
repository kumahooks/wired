// Package appstate persists the application state across runs.
package appstate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// State is the application state persisted across runs.
type State struct {
	Volume           int      `json:"volume"`             // the playback volume in percent.
	VolumeBeforeMute int      `json:"volume_before_mute"` // the volume a later unmute restores, 0 when not muted.
	PlayMode         string   `json:"play_mode"`          // the queue's play mode key.
	RepeatMode       string   `json:"repeat_mode"`        // the queue's repeat mode key.
	Queue            []string `json:"queue"`              // the queue's file paths in play order.
	PlayingPath      string   `json:"playing_path"`       // the loaded track's file path, empty when none.
	Playing          bool     `json:"playing"`            // whether the loaded track was playing rather than paused.
}

// Store reads and writes the state file. Writes are ordered by revision. Close drops every save that arrives after the final write.
type Store struct {
	mutex        sync.Mutex // guards lastRevision, closed, and the state file.
	path         string     // an explicit state file path.
	lastRevision uint64     // the newest revision attempted.
	closed       bool       // true once Close ran.
}

// New returns a Store backed by the default state file inside the user's config directory.
func New() *Store {
	return &Store{}
}

// NewAt returns a Store backed by the given state file path.
func NewAt(path string) *Store {
	return &Store{path: path}
}

// Load reads the state file. A missing file returns nil and no error.
func (store *Store) Load() (*State, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	statePath, err := store.resolvePath()
	if err != nil {
		return nil, err
	}

	stateData, err := os.ReadFile(statePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}

		return nil, fmt.Errorf("[appstate:Load] read state file: %w", err)
	}

	state := &State{Volume: defaultStateVolume}
	if err = json.Unmarshal(stateData, state); err != nil {
		return nil, fmt.Errorf("[appstate:Load] unmarshal state file: %w", err)
	}

	return state, nil
}

// Save writes the state when revision is newer than the last attempted write.
func (store *Store) Save(revision uint64, state State) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if store.closed {
		return nil
	}

	if revision <= store.lastRevision {
		return nil
	}

	store.lastRevision = revision

	return store.write(state)
}

// Close marks the store closed and writes the final state when revision is newer than the last attempted write.
func (store *Store) Close(revision uint64, state State) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if store.closed {
		return nil
	}

	store.closed = true

	if revision <= store.lastRevision {
		return nil
	}

	store.lastRevision = revision

	return store.write(state)
}

// resolvePath returns the store's explicit path, or the default state file path inside the user's config directory.
func (store *Store) resolvePath() (string, error) {
	if store.path != "" {
		return store.path, nil
	}

	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("[appstate:resolvePath] user config dir: %w", err)
	}

	return filepath.Join(dir, "wire_d", stateFileName), nil
}

// write atomically replaces the state file with the given state.
func (store *Store) write(state State) error {
	statePath, err := store.resolvePath()
	if err != nil {
		return err
	}

	if err = os.MkdirAll(filepath.Dir(statePath), stateDirPermission); err != nil {
		return fmt.Errorf("[appstate:write] create config dir: %w", err)
	}

	stateData, err := json.MarshalIndent(state, "", "\t")
	if err != nil {
		return fmt.Errorf("[appstate:write] marshal state: %w", err)
	}

	temporaryFile, err := os.CreateTemp(filepath.Dir(statePath), "state-*.tmp")
	if err != nil {
		return fmt.Errorf("[appstate:write] create temporary file: %w", err)
	}
	temporaryPath := temporaryFile.Name()

	if _, err = temporaryFile.Write(stateData); err != nil {
		temporaryFile.Close()
		os.Remove(temporaryPath)

		return fmt.Errorf("[appstate:write] write temporary file: %w", err)
	}

	if err = temporaryFile.Chmod(stateFilePermission); err != nil {
		temporaryFile.Close()
		os.Remove(temporaryPath)

		return fmt.Errorf("[appstate:write] chmod temporary file: %w", err)
	}

	if err = temporaryFile.Close(); err != nil {
		os.Remove(temporaryPath)

		return fmt.Errorf("[appstate:write] close temporary file: %w", err)
	}

	if err = os.Rename(temporaryPath, statePath); err != nil {
		os.Remove(temporaryPath)

		return fmt.Errorf("[appstate:write] rename temporary file: %w", err)
	}

	return nil
}
