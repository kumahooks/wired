// Package action defines the action contract between UI components and the UIModel. A component returns an Action from
// HandleMessage, while UIModel type-switches on it to decide state transitions and side effects.
package action

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// Action is any value a component returns from HandleMessage. UIModel type-switches on it.
type Action any

// Binding associates a key binding with its action. UIModel exposes a commandBindingsFor primitive where it returns
// all of the bindings given the current UI state.
type Binding struct {
	Keys   key.Binding
	Action Action
}

// Component is a UI unit the UIModel forwards messages to and receives actions from.
type Component interface {
	HandleMessage(msg tea.Msg) Action
}

// NoAction means the component consumed the message but requests nothing.
type NoAction struct{}

// QuitAction requests application termination.
type QuitAction struct{}

// OpenWhichKeyAction opens the card with all the relevant application keybindings.
type OpenWhichKeyAction struct{}

// ReloadConfigAction requests a config reload.
type ReloadConfigAction struct{}

// ReloadConfigFromInitAction requests a config reload from the initialization screen.
type ReloadConfigFromInitAction struct{}

// OpenConfigDirectoryAction requests the config directory to open in the operating system's file explorer.
type OpenConfigDirectoryAction struct{}

// OpenLibraryAction goes to the library screen.
type OpenLibraryAction struct{}

// LibrarySelectionChangedAction requests a cover refresh after the library's visible album set changed.
type LibrarySelectionChangedAction struct{}

// OpenPlaylistAction goes to the playlist screen.
type OpenPlaylistAction struct{}

// OpenLogsAction goes to the logs screen.
type OpenLogsAction struct{}

// OpenLibraryStatsAction opens the library stats overlay.
type OpenLibraryStatsAction struct{}

// OpenLastfmAction opens the last.fm overlay.
type OpenLastfmAction struct{}

// OpenMetatagsAction requests the metatags card for the track under the active view's cursor.
type OpenMetatagsAction struct{}

// ToggleOnboardingAction requests the onboarding card to open, or close when already open.
type ToggleOnboardingAction struct{}

// ReviewMusicBrainzProposalAction requests the pending automatic MusicBrainz proposal to open for review.
type ReviewMusicBrainzProposalAction struct{}

// MetatagsSaveAction carries the edited property values to write to the card's track.
type MetatagsSaveAction struct {
	TrackPath string
	Changes   map[string][]string
}

// MetatagsValidationFailedAction carries the reasons an edited metatags draft was not saved and the command that moves
// focus to the first invalid field.
type MetatagsValidationFailedAction struct {
	Messages []string
	Command  tea.Cmd
}

// MusicBrainzMetatagsAction requests a MusicBrainz lookup for the track the card is showing.
type MusicBrainzMetatagsAction struct{}

// MusicBrainzMetatagsCancelAction stops the MusicBrainz lookup flow and returns to the metatags card.
type MusicBrainzMetatagsCancelAction struct{}

// EnqueueAction requests the library's selection under the cursor to be appended to the playlist queue.
type EnqueueAction struct {
	ClearBefore bool
}

// PopTrackAction requests the track under the playlist queue's cursor to be popped from the queue.
type PopTrackAction struct{}

// ClearPlaylistAction requests the playlist queue to be emptied.
type ClearPlaylistAction struct{}

// ToggleRepeatModeAction requests the playlist queue's repeat mode to cycle.
type ToggleRepeatModeAction struct{}

// TogglePlayModeAction requests the playlist queue's play mode to cycle.
type TogglePlayModeAction struct{}

// PlayOrPauseAction requests the playlist's current track to play, or toggle pause when it is the one already loaded.
type PlayOrPauseAction struct{}

// PlayPauseLoadedAction requests the playlist's loaded track to play or pause.
type PlayPauseLoadedAction struct{}

// VolumeUpAction requests the playback volume to increase.
type VolumeUpAction struct{}

// VolumeDownAction requests the playback volume to decrease.
type VolumeDownAction struct{}

// ToggleVolumeMuteAction requests the playback volume to mute or unmute.
type ToggleVolumeMuteAction struct{}

// DiscoverLibraryFullAction requests a full re-discovery of the known library paths.
type DiscoverLibraryFullAction struct{}

// DiscoverLibraryNewAction requests a partial discovery of the known library paths.
type DiscoverLibraryNewAction struct{}

// LastfmAuthGetTokenAction initiates a new authentication process with the last.fm API.
type LastfmAuthGetTokenAction struct{}

// LastfmAuthAbortGetTokenAction aborts the ongoing authentication process.
type LastfmAuthAbortGetTokenAction struct{}

// LastfmAuthClearSessionAction clears the currently saved last.fm auth session, if any.
type LastfmAuthClearSessionAction struct{}

// OpenConfirmDialogAction requests the confirm dialog to open. The dialog carries ConfirmAction as data and dispatches
// it through the same action switch once the user confirms.
type OpenConfirmDialogAction struct {
	Text          string
	ConfirmLabel  string
	CancelLabel   string
	ConfirmAction Action
}

// ProceedFromInitAction requests to proceed to the next state, from init state.
type ProceedFromInitAction struct{}

// DisableOnboardingAction requests the onboarding card to never show again, persisting the config flag.
type DisableOnboardingAction struct{}

// ActionCommand carries a tea.Cmd for a component that needs a side effect but doesn't have a proper defined Action for it.
type ActionCommand struct {
	Command tea.Cmd
}
