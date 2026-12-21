package musicbrainzapi

// TrackMetadata is the metatag data resolved from MusicBrainz for one track.
type TrackMetadata struct {
	Title       string
	Album       string
	Artist      string
	AlbumArtist string
	Artists     []string
	TrackNumber string
	TrackTotal  string
	Date        string
	Label       string
	Genres      []string
}
