package metatags

// Layout constants for the file metatags view.
const (
	metatagsCardWidth    = 68 // the fixed content width of the overlay card before the frame adds frameOverhead.
	labelColumnWidth     = 12 // the fixed width reserved for the row labels.
	borderWidth          = 2  // the columns a card's left and right borders take.
	buttonRowLeftPadding = 1  // columns of whitespace kept at the left of the action buttons.

	editLabelGap   = " " // the blank column between an edit row's label and its input.
	editInputWidth = metatagsCardWidth - borderWidth - labelColumnWidth - len(
		editLabelGap,
	) // the columns an edit input fills beside its label.
)

// Decorative constants for the file metatags view.
const (
	headerTitle     = "file metatags"           // the screen's title line.
	headerSeparator = " · "                     // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "madre hoy quiero saltar" // the screen's subtitle.

	trackCardTitle   = "TRACK"   // the title of the card holding the track's identity.
	releaseCardTitle = "RELEASE" // the title of the card holding the release data.

	editButtonLabel        = "edit"        // the "edit" button's label.
	musicBrainzButtonLabel = "MusicBrainz" // the "MusicBrainz" button's label.
	saveButtonLabel        = "save"        // the "save" button's label.
	cancelButtonLabel      = "cancel"      // the "cancel" button's label.

	buttonSpacing            = " "  // the spacing string between the action buttons.
	emptyValueText           = "--" // the placeholder rendered for a tag with no values.
	multiValueInputSeparator = ";"  // the separator between the values of a multi-value edit input.

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the file metatags view."
)

// Tag fields for the file metatags view.
const (
	titleLabel       = "title"        // the title row label.
	albumLabel       = "album"        // the album row label.
	artistLabel      = "artist"       // the artist row label.
	albumArtistLabel = "album artist" // the album artist row label.
	artistsLabel     = "artists"      // the artists row label.
	trackNumberLabel = "track number" // the track number row label.
	trackTotalLabel  = "track total"  // the track total row label.
	dateLabel        = "date"         // the date row label.
	labelLabel       = "label"        // the label row label.
	genreLabel       = "genre"        // the genre row label.

	titleProperty       = "TITLE"       // the track title property.
	albumProperty       = "ALBUM"       // the album title property.
	artistProperty      = "ARTIST"      // the track artist property.
	albumArtistProperty = "ALBUMARTIST" // the album artist property.
	artistsProperty     = "ARTISTS"     // the track artists property.
	trackNumberProperty = "TRACKNUMBER" // the track position property.
	trackTotalProperty  = "TRACKTOTAL"  // the track total property.
	alternateTrackTotal = "TOTALTRACKS" // the alternate track total property.
	dateProperty        = "DATE"        // the release date property.
	yearProperty        = "YEAR"        // the fallback release year property.
	labelProperty       = "LABEL"       // the release label property.
	genreProperty       = "GENRE"       // the genre property.
)

// Bounds and formatting for the tag values the view renders.
const (
	maxTagFieldRunes     = 4096  // the most runes a tag value or its joined field carries before truncation.
	maxTrackNumberDigits = 4     // the most digits a track number or total carries before truncation.
	maxDateDigits        = 8     // the most digits a release date carries, YYYYMMDD.
	yearDigits           = 4     // the digits a release year carries.
	tagValueSeparator    = "; "  // the separator between multiple values of a tag field.
	truncationText       = "..." // appended when a tag field is truncated.
)

// Overlay constants for the file metatags card.
const (
	frameHorizontalPadding = 1                            // the blank columns the overlay card keeps on each side of its content.
	frameVerticalOverhead  = 2                            // the top and bottom border rows the frame adds around its content.
	frameOverhead          = 2*frameHorizontalPadding + 2 // the horizontal space the card's border and padding add around its content.
	zIndex                 = 20                           // the file metatags card's z-order in the overlay compositor.
)
