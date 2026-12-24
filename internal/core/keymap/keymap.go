// Package keymap loads the keymaps (keyboard commands) the application uses.
package keymap

import (
	"fmt"

	"charm.land/bubbles/v2/key"

	"wired/internal/core/config"
)

type ActionsKeyMap struct {
	ReloadConfig    key.Binding
	LibraryStats    key.Binding
	Lastfm          key.Binding
	Enqueue         key.Binding
	EnqueueAndClear key.Binding
	PopTrack        key.Binding
	RepeatMode      key.Binding
	PlayMode        key.Binding
	ClearPlaylist   key.Binding
	ToggleMute      key.Binding
	Metatags        key.Binding
}

type KeyMap struct {
	MoveLeft   key.Binding
	MoveRight  key.Binding
	MoveUp     key.Binding
	MoveDown   key.Binding
	MoveTop    key.Binding
	MoveBottom key.Binding

	Select                    key.Binding
	Quit                      key.Binding
	GoBack                    key.Binding
	ChangeMode                key.Binding
	ToggleOnboarding          key.Binding
	ReviewMusicBrainzProposal key.Binding

	NextField     key.Binding
	PreviousField key.Binding

	PlayPause       key.Binding
	PlayPauseLoaded key.Binding

	VolumeUp   key.Binding
	VolumeDown key.Binding

	ViewLibrary  key.Binding
	ViewPlaylist key.Binding
	ViewLogs     key.Binding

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
	toggleOnboardingKeys := canonicalTeaKeyNames(bindings.ToggleOnboarding)
	reviewMusicBrainzProposalKeys := canonicalTeaKeyNames(bindings.ReviewMusicBrainzProposal)
	nextFieldKeys := canonicalTeaKeyNames(bindings.NextField)
	previousFieldKeys := canonicalTeaKeyNames(bindings.PreviousField)

	playPauseKeys := canonicalTeaKeyNames(bindings.PlayPause)
	playLoadedKeys := canonicalTeaKeyNames(bindings.PlayPauseLoaded)

	volumeUpKeys := canonicalTeaKeyNames(bindings.VolumeUp)
	volumeDownKeys := canonicalTeaKeyNames(bindings.VolumeDown)

	viewLibraryKeys := canonicalTeaKeyNames(bindings.ViewLibrary)
	viewPlaylistKeys := canonicalTeaKeyNames(bindings.ViewPlaylist)
	viewLogsKeys := canonicalTeaKeyNames(bindings.ViewLogs)

	// Action keybinds (triggered through the whichkey flow).
	openActionsKeys := canonicalTeaKeyNames(bindings.OpenActions)
	reloadConfigKeys := canonicalTeaKeyNames(bindings.Actions.ReloadConfig)
	libraryStatsKeys := canonicalTeaKeyNames(bindings.Actions.LibraryStats)
	lastfmKeys := canonicalTeaKeyNames(bindings.Actions.Lastfm)
	enqueueKeys := canonicalTeaKeyNames(bindings.Actions.Enqueue)
	enqueueAndClearKeys := canonicalTeaKeyNames(bindings.Actions.EnqueueAndClear)
	popTrackKeys := canonicalTeaKeyNames(bindings.Actions.PopTrack)
	repeatModeKeys := canonicalTeaKeyNames(bindings.Actions.RepeatMode)
	playModeKeys := canonicalTeaKeyNames(bindings.Actions.PlayMode)
	clearPlaylistKeys := canonicalTeaKeyNames(bindings.Actions.ClearPlaylist)
	toggleMuteKeys := canonicalTeaKeyNames(bindings.Actions.ToggleMute)
	metatagsKeys := canonicalTeaKeyNames(bindings.Actions.Metatags)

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
	if len(bindings.ToggleOnboarding) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] toggle_onboarding must have at least one binding")
	}
	if len(bindings.ReviewMusicBrainzProposal) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] review_musicbrainz_proposal must have at least one binding")
	}
	if len(bindings.NextField) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] next_field must have at least one binding")
	}
	if len(bindings.PreviousField) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] previous_field must have at least one binding")
	}

	if len(bindings.PlayPause) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] play_pause must have at least one binding")
	}
	if len(bindings.PlayPauseLoaded) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] play_pause_loaded must have at least one binding")
	}

	if len(bindings.VolumeUp) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] volume_up must have at least one binding")
	}
	if len(bindings.VolumeDown) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] volume_down must have at least one binding")
	}

	if len(bindings.ViewLibrary) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] view_library must have at least one binding")
	}
	if len(bindings.ViewPlaylist) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] view_playlist must have at least one binding")
	}
	if len(bindings.ViewLogs) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] view_logs must have at least one binding")
	}

	// Specific actions through the whichkey flow (lead_key + keybind).
	if len(bindings.OpenActions) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] open_actions must have at least one binding")
	}
	if len(bindings.Actions.ReloadConfig) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] reload_config must have at least one binding")
	}
	if len(bindings.Actions.LibraryStats) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] library_stats must have at least one binding")
	}
	if len(bindings.Actions.Lastfm) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] lastfm must have at least one binding")
	}
	if len(bindings.Actions.Enqueue) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] enqueue must have at least one binding")
	}
	if len(bindings.Actions.EnqueueAndClear) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] enqueue_and_clear must have at least one binding")
	}
	if len(bindings.Actions.PopTrack) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] pop_track must have at least one binding")
	}
	if len(bindings.Actions.RepeatMode) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] repeat_mode must have at least one binding")
	}
	if len(bindings.Actions.PlayMode) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] play_mode must have at least one binding")
	}
	if len(bindings.Actions.ClearPlaylist) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] clear_playlist must have at least one binding")
	}
	if len(bindings.Actions.ToggleMute) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] toggle_mute must have at least one binding")
	}
	if len(bindings.Actions.Metatags) == 0 {
		return KeyMap{}, fmt.Errorf("[keymap:New] metatags must have at least one binding")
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
		toggleOnboardingKeys,
		reviewMusicBrainzProposalKeys,

		playPauseKeys,
		playLoadedKeys,

		volumeUpKeys,
		volumeDownKeys,

		viewLibraryKeys,
		viewPlaylistKeys,
		viewLogsKeys,

		openActionsKeys,
	}
	actionKeys := [][]string{
		reloadConfigKeys,
		libraryStatsKeys,
		lastfmKeys,
		enqueueKeys,
		enqueueAndClearKeys,
		popTrackKeys,
		repeatModeKeys,
		playModeKeys,
		clearPlaylistKeys,
		toggleMuteKeys,
		metatagsKeys,
	}
	// TODO: colissions with these editKeys could maybe mess with the other bindings and break screens. Is this really serious?
	editKeys := [][]string{
		nextFieldKeys,
		previousFieldKeys,
	}

	if err := rejectDuplicateKeys(generalKeys); err != nil {
		return KeyMap{}, err
	}
	if err := rejectDuplicateKeys(actionKeys); err != nil {
		return KeyMap{}, err
	}
	if err := rejectDuplicateKeys(editKeys); err != nil {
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

		Quit:                      newBinding(quitKeys, "quit"),
		GoBack:                    newBinding(goBackKeys, "go back"),
		OpenActions:               newBinding(openActionsKeys, "open actions"),
		ChangeMode:                newBinding(changeModeKeys, "change mode"),
		ToggleOnboarding:          newBinding(toggleOnboardingKeys, "toggle onboarding"),
		ReviewMusicBrainzProposal: newBinding(reviewMusicBrainzProposalKeys, "review MusicBrainz proposal"),

		NextField:     newBinding(nextFieldKeys, "next field"),
		PreviousField: newBinding(previousFieldKeys, "previous field"),

		PlayPause:       newBinding(playPauseKeys, "play or pause the selected track"),
		PlayPauseLoaded: newBinding(playLoadedKeys, "play or pause the loaded track"),

		VolumeUp:   newBinding(volumeUpKeys, "increase the volume"),
		VolumeDown: newBinding(volumeDownKeys, "decrease the volume"),

		ViewLibrary:  newBinding(viewLibraryKeys, "view library ui"),
		ViewPlaylist: newBinding(viewPlaylistKeys, "view playlist ui"),
		ViewLogs:     newBinding(viewLogsKeys, "view logs ui"),

		Actions: ActionsKeyMap{
			ReloadConfig:    newBinding(reloadConfigKeys, "reload config"),
			LibraryStats:    newBinding(libraryStatsKeys, "open library stats"),
			Lastfm:          newBinding(lastfmKeys, "open last.fm"),
			Enqueue:         newBinding(enqueueKeys, "enqueue selection"),
			EnqueueAndClear: newBinding(enqueueAndClearKeys, "clear then enqueue selection"),
			PopTrack:        newBinding(popTrackKeys, "pop track under cursor"),
			RepeatMode:      newBinding(repeatModeKeys, "change repeat mode"),
			PlayMode:        newBinding(playModeKeys, "change play mode"),
			ClearPlaylist:   newBinding(clearPlaylistKeys, "clear playlist queue"),
			ToggleMute:      newBinding(toggleMuteKeys, "mute/unmute playback"),
			Metatags:        newBinding(metatagsKeys, "open metatags"),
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
