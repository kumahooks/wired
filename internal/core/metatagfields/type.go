package metatagfields

// FieldKey identifies an edit field when storing, focusing, and validating.
type FieldKey string

// Field keys in render order.
const (
	TitleFieldKey       FieldKey = "title"        // the track title field.
	AlbumFieldKey       FieldKey = "album"        // the album title field.
	ArtistFieldKey      FieldKey = "artist"       // the track artist field.
	AlbumArtistFieldKey FieldKey = "album_artist" // the album artist field.
	ArtistsFieldKey     FieldKey = "artists"      // the track artists field.
	TrackNumberFieldKey FieldKey = "track_number" // the track number field.
	TrackTotalFieldKey  FieldKey = "track_total"  // the track total field.
	DateFieldKey        FieldKey = "date"         // the release date field.
	LabelFieldKey       FieldKey = "label"        // the release label field.
	GenreFieldKey       FieldKey = "genre"        // the genre field.

	NoFieldKey FieldKey = "" // the absence of an edit field.
)

// Card is the card a field renders in.
type Card uint8

const (
	TrackCard   Card = iota // the card holding the track's identity values.
	ReleaseCard             // the card holding the track's release values.
)

// Kind decides how a field's values are read and written.
type Kind uint8

const (
	SingleValueKind Kind = iota // one property with one value.
	MultiValueKind              // one property with many values.
	DateKind                    // DATE, falling back to YEAR.
	TrackNumberKind             // TRACKNUMBER expanded into track number and total rows.
)

// Mask decides which characters an edit input takes.
type Mask uint8

const (
	FreeTextMask Mask = iota // any character.
	DigitsMask               // ASCII digits only.
	DateMask                 // ASCII digits only, with a date mask format.
)

// tagField is one tag in the file's editable schema.
type tagField struct {
	Key      FieldKey
	Label    string
	Card     Card
	Kind     Kind
	Property string
}

// Field is a field ready for display, editing, or diffing.
type Field struct {
	Label         string // the row's display label.
	Card          Card   // the card the row renders in.
	Kind          Kind   // how the edited value is written.
	Property      string // the field's own property.
	Value         string // the field's display value.
	Mask          Mask   // the character set the input takes.
	TotalEmbedded bool   // true when the total lived inside the TRACKNUMBER property.
}

// Row is a tag ready for render.
type Row struct {
	Label string
	Value string
}
