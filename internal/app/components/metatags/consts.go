package metatags

// Layout constants for the metatags view.
const (
	metatagsCardWidth    = 68 // the fixed content width of the overlay card before the frame adds frameOverhead.
	labelColumnWidth     = 12 // the fixed width reserved for the row labels.
	borderWidth          = 2  // the columns a card's left and right borders take.
	buttonRowLeftPadding = 1  // columns of whitespace kept at the left of the action buttons.

	// editLabelGap is the blank column between an edit row's label and its input.
	editLabelGap = " "
	// editInputWidth represents the columns an edit input fills beside its label.
	editInputWidth = metatagsCardWidth - borderWidth - labelColumnWidth - len(editLabelGap)
)

// Decorative constants for the metatags view.
const (
	headerTitle     = "metatags"                // the screen's title line.
	headerSeparator = " · "                     // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "madre hoy quiero saltar" // the screen's subtitle.

	trackCardTitle   = "TRACK"   // the title of the card holding the track's identity.
	releaseCardTitle = "RELEASE" // the title of the card holding the release data.

	editButtonLabel        = "edit"        // the "edit" button's label.
	musicBrainzButtonLabel = "MusicBrainz" // the "MusicBrainz" button's label.
	saveButtonLabel        = "save"        // the "save" button's label.
	cancelButtonLabel      = "cancel"      // the "cancel" button's label.

	buttonSpacing  = " "  // the spacing string between the action buttons.
	emptyValueText = "--" // the placeholder rendered for a tag with no values.

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the metatags view."
)

// Overlay constants for the metatags card.
const (
	frameHorizontalPadding = 1                            // the blank columns the overlay card keeps on each side of its content.
	frameVerticalOverhead  = 2                            // the top and bottom border rows the frame adds around its content.
	frameOverhead          = 2*frameHorizontalPadding + 2 // the horizontal space the card's border and padding add around its content.
	zIndex                 = 20                           // the metatags card's z-order in the overlay compositor.
)
