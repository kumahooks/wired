package metatags

import (
	"charm.land/bubbles/v2/textinput"

	"wired/internal/core/audio"
	"wired/internal/core/keymap"
)

// viewMode decides whether the card renders tag values or edit inputs.
type viewMode int

const (
	displayMode viewMode = iota // the card renders the tag values.
	editingMode                 // the card renders one text input per tag field.
)

// tagCard is the card a field renders in.
type tagCard uint8

const (
	trackCard   tagCard = iota // the card holding the track's identity values.
	releaseCard                // the card holding the track's release values.
)

// tagKind decides how a field's values are read and written.
type tagKind uint8

const (
	singleValueKind tagKind = iota // one property with one value.
	multiValueKind                 // one property with many values.
	dateKind                       // DATE, falling back to YEAR.
	trackNumberKind                // TRACKNUMBER expanded into track number and total rows.
)

// editMask decides which characters an edit input takes.
type editMask uint8

const (
	freeTextMask editMask = iota // any character.
	digitsMask                   // ASCII digits only.
	dateMask                     // ASCII digits only, with a date mask format.
)

// editFieldKey identifies an edit field when storing, focusing, and validating.
type editFieldKey string

const (
	titleFieldKey       editFieldKey = "title"        // the track title field.
	albumFieldKey       editFieldKey = "album"        // the album title field.
	artistFieldKey      editFieldKey = "artist"       // the track artist field.
	albumArtistFieldKey editFieldKey = "album_artist" // the album artist field.
	artistsFieldKey     editFieldKey = "artists"      // the track artists field.
	trackNumberFieldKey editFieldKey = "track_number" // the track number field.
	trackTotalFieldKey  editFieldKey = "track_total"  // the track total field.
	dateFieldKey        editFieldKey = "date"         // the release date field.
	labelFieldKey       editFieldKey = "label"        // the release label field.
	genreFieldKey       editFieldKey = "genre"        // the genre field.

	noEditFieldKey editFieldKey = ""
)

// tagField is one tag of the card.
type tagField struct {
	key      editFieldKey
	label    string
	card     tagCard
	kind     tagKind
	property string
}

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

// tagRow is a tag ready for render.
type tagRow struct {
	label string
	value string
}

// editField is a tag ready for an edit input.
type editField struct {
	label         string   // label is the row's display label.
	card          tagCard  // card is the card the row renders in.
	kind          tagKind  // kind decides how the edited value is written.
	property      string   // property is the field's own property.
	value         string   // value is the field's display value, which the input is seeded from and compared against.
	mask          editMask // mask is the character set the input takes.
	totalEmbedded bool     // totalEmbedded reports the total lived inside the TRACKNUMBER property.
}

// editInput pairs a field's metadata with its text input.
type editInput struct {
	field editField
	input textinput.Model
}

// Model holds the file metatags view state.
type Model struct {
	trackRows   []tagRow // the tags rendered in the "Track" card.
	releaseRows []tagRow // the tags rendered in the "Release" card.

	// trackPath is the file the card is showing.
	trackPath string

	// metatags are the properties the card was opened with.
	metatags audio.FileMetatags

	// mode decides whether the card renders values or edit inputs.
	mode viewMode

	editInputs map[editFieldKey]editInput // the edit fields and their respective inputs.
	editOrder  []editFieldKey             // the edit keys in render and focus order.

	cursorPosition int          // indexes the button row in both modes.
	focusedField   editFieldKey // the focused edit field, or noEditFieldKey when the button row holds the focus.

	// keyMap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
