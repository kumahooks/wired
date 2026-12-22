package musicbrainz

// Layout constants for the MusicBrainz view.
const (
	baseCardWidth         = 87  // the base content width of the MusicBrainz card before content expands it.
	maxCardWidth          = 102 // the widest content width the MusicBrainz card may expand to.
	minCardContentWidth   = 48  // the narrowest content width before falling back to the tiny window message.
	labelColumnWidth      = 12  // the fixed width reserved for the row labels.
	fieldValueLeftPadding = 3   // the columns of whitespace kept between a field key and its value.
	borderWidth           = 2   // the columns a card's left and right borders take.
	buttonRowLeftPadding  = 1   // columns of whitespace kept at the left of the action buttons.
)

// Decorative constants for the MusicBrainz view.
const (
	headerTitle     = "musicbrainz"             // the screen's title line.
	headerSeparator = " · "                     // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "madre hoy quiero saltar" // the screen's subtitle.

	trackCardTitle   = "TRACK"   // the title of the card holding the track's identity.
	releaseCardTitle = "RELEASE" // the title of the card holding the release data.

	applyButtonLabel        = "apply"                                    // the "apply" button's label.
	cancelButtonLabel       = "cancel"                                   // the "cancel" button's label.
	applyDialogText         = "apply the proposed changes to this file?" // the confirm dialog's prompt.
	applyDialogConfirmLabel = "apply"                                    // the confirm dialog's confirm label.
	applyDialogCancelLabel  = "cancel"                                   // the confirm dialog's cancel label.

	buttonSpacing      = " "                       // the spacing string between the action buttons.
	emptyValueText     = "--"                      // the placeholder rendered for a tag with no values.
	loadingText        = "querying MusicBrainz..." // the status line rendered while a lookup runs.
	diffRemovedPrefix  = "(-) "                    // the prefix of a removed value line.
	diffAddedPrefix    = "(+) "                    // the prefix of an added value line.
	diffAcceptedMarker = "[x]"                     // the marker of an accepted change.
	diffRejectedMarker = "[ ]"                     // the marker of a rejected change.

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the MusicBrainz view."
)

// Overlay constants for the MusicBrainz card.
const (
	frameHorizontalPadding = 1                            // the blank columns the overlay card keeps on each side of its content.
	frameVerticalOverhead  = 2                            // the top and bottom border rows the frame adds around its content.
	frameOverhead          = 2*frameHorizontalPadding + 2 // the horizontal space the card's border and padding add around its content.
	zIndex                 = 20                           // the MusicBrainz card's stacking order in the overlay compositor.
)
