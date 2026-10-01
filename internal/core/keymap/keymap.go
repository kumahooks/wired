// Package keymap loads the keymaps (keyboard commands) the application uses.
package keymap

import (
	"fmt"

	"charm.land/bubbles/v2/key"

	"wired/internal/core/config"
)

type ActionsKeyMap struct {
	ReloadConfig key.Binding
	EnqueueTrack key.Binding
	EnqueueAlbum key.Binding
	PopTrack     key.Binding
}

type KeyMap struct {
	MoveLeft   key.Binding
	MoveRight  key.Binding
	MoveUp     key.Binding
	MoveDown   key.Binding
	MoveTop    key.Binding
	MoveBottom key.Binding

	Select     key.Binding
	Quit       key.Binding
	GoBack     key.Binding
	ChangeMode key.Binding
	RepeatMode key.Binding

	PlayPause key.Binding

	ViewLibrary      key.Binding
	ViewPlaylist     key.Binding
	ViewLibraryStats key.Binding

	OpenActions key.Binding
	Actions     ActionsKeyMap
}

// New initializes all of the keybindings recognized by the application.
func New(bindings config.KeybindMapping) (KeyMap, error) {
	// General keybinds.
	moveLeftKeys := canonicalTeaKeyNames(bindings.MoveLeft)
	moveRightKeys := canonicalTeaKeyNames(bindings.MoveRight)
	moveUpKeys := canonicalTeaKeyNames(bindings.MoveUp)
	moveDownKeys := canonicalTeaKeyNames(bindings.MoveDown)
	moveTopKeys := canonicalTeaKeyNames(bindings.MoveTop)
	moveBottomKeys := canonicalTeaKeyNames(bindings.MoveBottom)

	selectKeys := canonicalTeaKeyNames(bindings.Select)
	quitKeys := canonicalTeaKeyNames(bindings.Quit)
	goBackKeys := canonicalTeaKeyNames(bindings.GoBack)
	changeModeKeys := canonicalTeaKeyNames(bindings.ChangeMode)
	repeatModeKeys := canonicalTeaKeyNames(bindings.RepeatMode)

	playPauseKeys := canonicalTeaKeyNames(bindings.PlayPause)

	viewLibraryKeys := canonicalTeaKeyNames(bindings.ViewLibrary)
	viewPlaylistKeys := canonicalTeaKeyNames(bindings.ViewPlaylist)
	viewLibraryStatsKeys := canonicalTeaKeyNames(bindings.ViewLibraryStats)

	// Action keybinds (triggered through the whichkey flow).
	openActionsKeys := canonicalTeaKeyNames(bindings.OpenActions)
	reloadConfigKeys := canonicalTeaKeyNames(bindings.Actions.ReloadConfig)
	enqueueTrackKeys := canonicalTeaKeyNames(bindings.Actions.EnqueueTrack)
	enqueueAlbumKeys := canonicalTeaKeyNames(bindings.Actions.EnqueueAlbum)
	popTrackKeys := canonicalTeaKeyNames(bindings.Actions.PopTrack)

	if len(bindings.MoveLeft) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] move_left must have at least one binding")
	}
	if len(bindings.MoveRight) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] move_right must have at least one binding")
	}
	if len(bindings.MoveUp) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] move_up must have at least one binding")
	}
	if len(bindings.MoveDown) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] move_down must have at least one binding")
	}
	if len(bindings.MoveTop) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] move_top must have at least one binding")
	}
	if len(bindings.MoveBottom) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] move_bottom must have at least one binding")
	}

	if len(bindings.Select) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] select must have at least one binding")
	}
	if len(bindings.Quit) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] quit must have at least one binding")
	}
	if len(bindings.GoBack) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] go_back must have at least one binding")
	}
	if len(bindings.ChangeMode) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] change_mode must have at least one binding")
	}
	if len(bindings.RepeatMode) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] repeat_mode must have at least one binding")
	}

	if len(bindings.PlayPause) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] play_pause must have at least one binding")
	}

	if len(bindings.ViewLibrary) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] view_library must have at least one binding")
	}
	if len(bindings.ViewPlaylist) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] view_playlist must have at least one binding")
	}
	if len(bindings.ViewLibraryStats) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] view_library_stats must have at least one binding")
	}

	// Specific actions through the whichkey flow (lead_key + keybind).
	if len(bindings.OpenActions) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] open_actions must have at least one binding")
	}
	if len(bindings.Actions.ReloadConfig) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] reload_config must have at least one binding")
	}
	if len(bindings.Actions.EnqueueTrack) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] enqueue_track must have at least one binding")
	}
	if len(bindings.Actions.EnqueueAlbum) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] enqueue_album must have at least one binding")
	}
	if len(bindings.Actions.PopTrack) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] pop_track must have at least one binding")
	}

	generalKeys := [][]string{
		moveLeftKeys,
		moveRightKeys,
		moveUpKeys,
		moveDownKeys,
		moveTopKeys,
		moveBottomKeys,

		selectKeys,
		quitKeys,
		goBackKeys,
		changeModeKeys,

		repeatModeKeys,

		playPauseKeys,

		viewLibraryKeys,
		viewPlaylistKeys,
		viewLibraryStatsKeys,

		openActionsKeys,
	}
	actionKeys := [][]string{
		reloadConfigKeys,
		enqueueTrackKeys,
		enqueueAlbumKeys,
		popTrackKeys,
	}

	if err := rejectDuplicateKeys(generalKeys); err != nil {
		return KeyMap{}, err
	}
	if err := rejectDuplicateKeys(actionKeys); err != nil {
		return KeyMap{}, err
	}

	return KeyMap{
		MoveLeft:   newBinding(moveLeftKeys, "move left"),
		MoveRight:  newBinding(moveRightKeys, "move right"),
		MoveUp:     newBinding(moveUpKeys, "scroll up"),
		MoveDown:   newBinding(moveDownKeys, "scroll down"),
		MoveTop:    newBinding(moveTopKeys, "scroll to top"),
		MoveBottom: newBinding(moveBottomKeys, "scroll to bottom"),
		Select:     newBinding(selectKeys, "select"),

		Quit:        newBinding(quitKeys, "quit"),
		GoBack:      newBinding(goBackKeys, "go back"),
		OpenActions: newBinding(openActionsKeys, "open actions"),
		ChangeMode:  newBinding(changeModeKeys, "change mode"),

		RepeatMode: newBinding(repeatModeKeys, "change repeat mode"),

		PlayPause: newBinding(playPauseKeys, "play or pause"),

		ViewLibrary:      newBinding(viewLibraryKeys, "view library ui"),
		ViewPlaylist:     newBinding(viewPlaylistKeys, "view playlist ui"),
		ViewLibraryStats: newBinding(viewLibraryStatsKeys, "view library stats ui"),

		Actions: ActionsKeyMap{
			ReloadConfig: newBinding(reloadConfigKeys, "reload config"),
			EnqueueTrack: newBinding(enqueueTrackKeys, "enqueue the selected track"),
			EnqueueAlbum: newBinding(enqueueAlbumKeys, "enqueue the selected album"),
			PopTrack:     newBinding(popTrackKeys, "pop the track under the cursor"),
		},
	}, nil
}

func newBinding(keys []string, description string) key.Binding {
	primary := keys[0]

	return key.NewBinding(
		key.WithKeys(keys...),
		key.WithHelp(primary, description),
	)
}

// keyAliases maps config-spelled key names to bubbletea's rendered keystroke strings.
var keyAliases = map[string]string{
	"escape": "esc",
}

// canonicalTeaKeyNames rewrites config key names to the runtime keystroke spelling the key.Matches comparison uses.
func canonicalTeaKeyNames(keys []string) []string {
	canonicalKeys := make([]string, 0, len(keys))
	for _, keyName := range keys {
		if alias, isAliased := keyAliases[keyName]; isAliased {
			canonicalKeys = append(canonicalKeys, alias)
			continue
		}

		canonicalKeys = append(canonicalKeys, keyName)
	}

	return canonicalKeys
}

// rejectDuplicateKeys rejects any key string appearing in more than one of the given binding lists, or twice in one list.
func rejectDuplicateKeys(keyLists [][]string) error {
	seenKeys := make(map[string]bool)
	for _, keys := range keyLists {
		for _, binding := range keys {
			if seenKeys[binding] {
				return fmt.Errorf("[keymap:New] duplicate keybinding %q", binding)
			}

			seenKeys[binding] = true
		}
	}

	return nil
}
