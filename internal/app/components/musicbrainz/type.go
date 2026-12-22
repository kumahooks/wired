package musicbrainz

import (
	"charm.land/bubbles/v2/spinner"

	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/metatagfields"
	"wired/internal/core/musicbrainzapi"
)

// viewMode decides whether the card renders a lookup or diff review.
type viewMode int

const (
	inactiveMode viewMode = iota // the card holds no lookup or review.
	loadingMode                  // the card renders a MusicBrainz lookup in progress.
	reviewMode                   // the card renders the MusicBrainz diff proposal.
)

// actionButton maps a button to the action it produces on select.
type actionButton int

const (
	applyAction actionButton = iota
	cancelAction
)

// button is a selectable action rendered in the button row.
type button struct {
	label  string
	action actionButton
}

// diffField is one changed tag field proposed by MusicBrainz.
type diffField struct {
	key      metatagfields.FieldKey // key identifies the field.
	card     metatagfields.Card     // card is the card the field renders in.
	label    string                 // label is the field's display label.
	oldValue string                 // oldValue is the card's current display value.
	newValue string                 // newValue is the MusicBrainz proposed display value.
	accepted bool                   // accepted reports whether the change will be applied.
}

// Model holds the MusicBrainz view state.
type Model struct {
	trackPath string
	// the file the card is showing.
	metatags audio.Metatags
	// the properties the card was opened with.
	mode viewMode
	// decides whether the card renders a lookup or review.

	diffs          []diffField            // changed fields in render and focus order.
	focusedField   metatagfields.FieldKey // the focused diff field, or no field when the button row holds focus.
	cursorPosition int                    // indexes the button row.

	// keyMap is used to properly map actions.
	keyMap keymap.KeyMap

	lookupProgress *musicbrainzapi.LookupProgress // reports the running lookup's attempt progress.
	attempt        int                            // the 1-based attempt currently running.
	totalAttempts  int                            // the maximum number of attempts for the running lookup.

	// spinner animates the MusicBrainz lookup status while a lookup is ongoing.
	spinner spinner.Model

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
