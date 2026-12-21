package metatags

import (
	"charm.land/bubbles/v2/textinput"

	"wired/internal/core/audio"
	"wired/internal/core/keymap"
	"wired/internal/core/metatagfields"
)

// viewMode decides whether the card renders tag values or edit inputs.
type viewMode int

const (
	displayMode viewMode = iota // the card renders the tag values.
	editingMode                 // the card renders one text input per tag field.
)

// actionButton maps a button to the action it produces on select.
type actionButton int

const (
	editMetatagsAction actionButton = iota
	musicBrainzMetatagsAction
	saveMetatagsAction
	cancelMetatagsAction
)

// button is a selectable action rendered in the button row.
type button struct {
	label  string
	action actionButton
}

// editInput pairs a field's metadata with its text input.
type editInput struct {
	field metatagfields.Field
	input textinput.Model
}

// Model holds the metatags view state.
type Model struct {
	trackRows   []metatagfields.Row // the tags rendered in the "Track" card.
	releaseRows []metatagfields.Row // the tags rendered in the "Release" card.

	// trackPath is the file the card is showing.
	trackPath string

	// metatags are the properties the card was opened with.
	metatags audio.Metatags

	// mode decides whether the card renders values or edit inputs.
	mode viewMode

	editInputs map[metatagfields.FieldKey]editInput // the edit fields and their respective inputs.
	editOrder  []metatagfields.FieldKey             // the edit keys in render and focus order.

	cursorPosition int                    // indexes the button row in both modes.
	focusedField   metatagfields.FieldKey // the focused edit field, or metatagfields.NoFieldKey when the button row holds the focus.

	// keyMap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
