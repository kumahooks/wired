package metatagfields

// Labels for the editable tag fields.
const (
	TitleLabel       = "title"        // the title row label.
	AlbumLabel       = "album"        // the album row label.
	ArtistLabel      = "artist"       // the artist row label.
	AlbumArtistLabel = "album artist" // the album artist row label.
	ArtistsLabel     = "artists"      // the artists row label.
	TrackNumberLabel = "track number" // the track number row label.
	TrackTotalLabel  = "track total"  // the track total row label.
	DateLabel        = "date"         // the date row label.
	LabelLabel       = "label"        // the label row label.
	GenreLabel       = "genre"        // the genre row label.
)

// Audio file property names for the editable tag fields.
const (
	TitleProperty       = "TITLE"       // the track title property.
	AlbumProperty       = "ALBUM"       // the album title property.
	ArtistProperty      = "ARTIST"      // the track artist property.
	AlbumArtistProperty = "ALBUMARTIST" // the album artist property.
	ArtistsProperty     = "ARTISTS"     // the track artists property.
	TrackNumberProperty = "TRACKNUMBER" // the track position property.
	TrackTotalProperty  = "TRACKTOTAL"  // the track total property.
	AlternateTrackTotal = "TOTALTRACKS" // the alternate track total property.
	DateProperty        = "DATE"        // the release date property.
	YearProperty        = "YEAR"        // the fallback release year property.
	LabelProperty       = "LABEL"       // the release label property.
	GenreProperty       = "GENRE"       // the genre property.
)

// Bounds and formatting constants for tag values.
const (
	MaxTagFieldRunes     = 4096  // the most runes a tag value or its joined field carries before truncation.
	MaxTrackNumberDigits = 4     // the most digits a track number or total carries before truncation.
	maxDateDigits        = 8     // the most digits a release date carries, YYYYMMDD.
	yearDigits           = 4     // the digits a release year carries.
	tagValueSeparator    = "; "  // the separator between multiple values of a tag field.
	TruncationText       = "..." // appended when a tag field is truncated.
	multiValueSeparator  = ";"   // the separator between the values of an edit input with many values.
)
