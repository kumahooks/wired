// Package musicbrainz implements the overlay view for looking up and applying MusicBrainz metadata.
package musicbrainz

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/metatagfields"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/theme"
)

// New returns a Model with the default theme.
func New(defaultKeyMap keymap.KeyMap) *Model {
	style := newStyle(theme.Default())

	return &Model{
		focusedField: metatagfields.NoFieldKey,
		keyMap:       defaultKeyMap,
		spinner:      spinner.New(spinner.WithSpinner(spinner.Jump), spinner.WithStyle(style.muted)),
		style:        style,
	}
}

// ApplyTheme rebuilds the component style from a resolved `theme.Theme`.
func (model *Model) ApplyTheme(resolvedTheme theme.Theme) {
	model.style = newStyle(resolvedTheme)
	model.spinner.Style = model.style.muted
}

// ApplyKeyMap stores the keymap used for navigation and button selection.
func (model *Model) ApplyKeyMap(resolvedKeyMap keymap.KeyMap) {
	model.keyMap = resolvedKeyMap
}

// StartSpinnerTick arms the spinner's frame chain while a lookup is happening.
func (model *Model) StartSpinnerTick() tea.Cmd {
	return model.spinner.Tick
}

// UpdateSpinner feeds a spinner tick into the component's spinner, forwarding the next frame command.
func (model *Model) UpdateSpinner(message spinner.TickMsg) tea.Cmd {
	if model.mode != loadingMode {
		return nil
	}

	model.syncLookupProgress()

	updatedSpinner, command := model.spinner.Update(message)
	model.spinner = updatedSpinner

	return command
}

// Open initializes the MusicBrainz view for a track and puts it in loading mode.
func (model *Model) Open(trackPath string, metatags audio.Metatags, progress *musicbrainzapi.LookupProgress) {
	model.trackPath = trackPath
	model.metatags = metatags.Clone()
	model.lookupProgress = progress
	model.beginLookup()
	model.syncLookupProgress()
}

// OpenProposal seeds the card with a prefetched metadata proposal and enters review mode.
func (model *Model) OpenProposal(proposal musicbrainzapi.Proposal) int {
	model.Reset()

	model.trackPath = proposal.TrackPath
	model.metatags = proposal.Metatags.Clone()

	return model.OpenReview(proposal.Metadata)
}

// OpenReview computes the diff between the base metatags and the MusicBrainz metadata and enters review mode.
func (model *Model) OpenReview(metadata musicbrainzapi.TrackMetadata) int {
	diffs := buildDiffs(model.metatags, metadata)
	if len(diffs) == 0 {
		return 0
	}

	model.mode = reviewMode
	model.diffs = diffs
	model.cursorPosition = 0
	model.focusedField = metatagfields.NoFieldKey

	return len(diffs)
}

// Reset clears the view state after the overlay closes.
func (model *Model) Reset() {
	model.trackPath = ""
	model.metatags = nil
	model.lookupProgress = nil
	model.attempt = 0
	model.totalAttempts = 0
	model.mode = inactiveMode
	model.diffs = nil
	model.cursorPosition = 0
	model.focusedField = metatagfields.NoFieldKey
}

// TrackPath returns the file the MusicBrainz view is showing.
func (model *Model) TrackPath() string {
	return model.trackPath
}

// HandleMessage handles keyboard navigation, button selection, and diff toggles.
func (model *Model) HandleMessage(message tea.Msg) action.Action {
	keyPress, ok := message.(tea.KeyPressMsg)
	if !ok {
		return action.NoAction{}
	}

	switch model.mode {
	case loadingMode:
		return model.handleLoadingKeyPress(keyPress)
	case reviewMode:
		return model.handleReviewKeyPress(keyPress)
	default:
		return action.NoAction{}
	}
}

// beginLookup puts the card in loading mode until the next lookup result arrives.
func (model *Model) beginLookup() {
	model.mode = loadingMode
	model.diffs = nil
	model.cursorPosition = 0
	model.focusedField = metatagfields.NoFieldKey
}

// syncLookupProgress copies the running lookup's attempt progress into the render state.
func (model *Model) syncLookupProgress() {
	if model.lookupProgress == nil {
		return
	}

	model.attempt = max(model.lookupProgress.Attempt(), 1)
	model.totalAttempts = model.lookupProgress.Total()
}

// handleLoadingKeyPress lets escape abort the running lookup.
func (model *Model) handleLoadingKeyPress(keyPress tea.KeyPressMsg) action.Action {
	if key.Matches(keyPress, model.keyMap.GoBack) {
		return action.MusicBrainzMetatagsCancelAction{}
	}

	return action.NoAction{}
}

// handleReviewKeyPress navigates and toggles the proposed diff fields, and handles apply and cancel.
func (model *Model) handleReviewKeyPress(keyPress tea.KeyPressMsg) action.Action {
	switch {
	case key.Matches(keyPress, model.keyMap.GoBack):
		return action.MusicBrainzMetatagsCancelAction{}
	case key.Matches(keyPress, model.keyMap.MoveDown), key.Matches(keyPress, model.keyMap.NextField):
		model.moveReviewFocus(1)
	case key.Matches(keyPress, model.keyMap.MoveUp), key.Matches(keyPress, model.keyMap.PreviousField):
		model.moveReviewFocus(-1)
	case key.Matches(keyPress, model.keyMap.Select):
		if model.focusedField == metatagfields.NoFieldKey {
			return model.activateButton(model.currentButton())
		}

		model.toggleDiff(model.focusedField)
	case key.Matches(keyPress, model.keyMap.MoveLeft):
		if model.focusedField == metatagfields.NoFieldKey {
			model.moveButtonFocus(-1)
		}
	case key.Matches(keyPress, model.keyMap.MoveRight):
		if model.focusedField == metatagfields.NoFieldKey {
			model.moveButtonFocus(1)
		}
	}

	return action.NoAction{}
}
