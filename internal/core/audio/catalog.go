package audio

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

const (
	unknownArtistName = "(unknown artist)" // display label for a file missing its Artist tag.
	unknownAlbumName  = "(unknown album)"  // display label for a file missing its Album tag.
	albumKeySeparator = "\x00"             // the separator used to store an `artist:album` key.
)

// ArtistEntry is one artist in the catalog.
type ArtistEntry struct {
	Key    string        // the identity cursors address the artist by.
	Name   string        // the artist's display name.
	Albums []*AlbumEntry // the artist's albums, sorted by display name.
}

// AlbumEntry is one album in the catalog.
type AlbumEntry struct {
	Key   string       // the identity cursors address the album by.
	Name  string       // the album's display name.
	Files []*AudioFile // the album's files, sorted by track then title then path.
}

// TrackPaths returns the album's track paths in catalog order.
func (album *AlbumEntry) TrackPaths() []string {
	if album == nil {
		return nil
	}

	trackPaths := make([]string, 0, len(album.Files))
	for _, file := range album.Files {
		if file != nil {
			trackPaths = append(trackPaths, file.Path)
		}
	}

	return trackPaths
}

// TrackPathsEqual reports whether the album's track paths match the given paths in order.
func (album *AlbumEntry) TrackPathsEqual(trackPaths []string) bool {
	if album == nil {
		return false
	}

	index := 0
	for _, file := range album.Files {
		if file == nil {
			continue
		}

		if index >= len(trackPaths) || file.Path != trackPaths[index] {
			return false
		}

		index++
	}

	return index == len(trackPaths)
}

// Catalog is a read-only, pre-sorted snapshot of a Library's browsable structure. It is built once by the root handlers
// and is not supposed to mutate after that.
type Catalog struct {
	Artists []*ArtistEntry // every artist, sorted by name.
	Albums  []*AlbumEntry  // every album across artists, sorted by display name.
}

// BuildCatalog derives the library's browsable structure from its files. Files with an empty album tag group under
// an "(unknown album)" entry of their artist, and files with an empty artist tag group under an "(unknown artist)" entry.
func BuildCatalog(library *Library) *Catalog {
	catalog := &Catalog{}
	if library == nil {
		return catalog
	}

	// artistBuckets and albumBuckets accumulate the groupings before they get sorted into entries.
	type albumBucket struct {
		key    string
		artist *ArtistEntry
		name   string
		files  []*AudioFile
	}

	artistBuckets := map[string]*ArtistEntry{}
	albumBuckets := map[string]*albumBucket{}

	for _, audioFile := range library.File {
		if audioFile == nil {
			continue
		}

		artistName := audioFile.Artist
		if artistName == "" {
			artistName = unknownArtistName
		}

		artistEntry, knownArtist := artistBuckets[artistName]
		if !knownArtist {
			artistEntry = &ArtistEntry{Key: artistName, Name: artistName}
			artistBuckets[artistName] = artistEntry
		}

		albumName := audioFile.Album
		if albumName == "" {
			albumName = unknownAlbumName
		}

		// the album key is the artist's key plus its album name, joined by the separator.
		albumKey := artistName + albumKeySeparator + albumName

		albumEntry, knownAlbum := albumBuckets[albumKey]
		if !knownAlbum {
			albumEntry = &albumBucket{key: albumKey, artist: artistEntry, name: albumName}
			albumBuckets[albumKey] = albumEntry
		}

		albumEntry.files = append(albumEntry.files, audioFile)
	}

	catalog.Albums = make([]*AlbumEntry, 0, len(albumBuckets))
	for _, bucket := range albumBuckets {
		albumEntry := &AlbumEntry{
			Key:   bucket.key,
			Name:  bucket.name,
			Files: sortFiles(bucket.files),
		}

		catalog.Albums = append(catalog.Albums, albumEntry)
		bucket.artist.Albums = append(bucket.artist.Albums, albumEntry)
	}

	catalog.Artists = make([]*ArtistEntry, 0, len(artistBuckets))
	for _, artistEntry := range artistBuckets {
		sortAlbumEntries(artistEntry.Albums)
		catalog.Artists = append(catalog.Artists, artistEntry)
	}

	sortArtistEntries(catalog.Artists)
	sortAlbumEntries(catalog.Albums)

	return catalog
}

// sortFiles returns the files sorted by track number compared numerically, then title, then path.
func sortFiles(files []*AudioFile) []*AudioFile {
	slices.SortFunc(files, func(left *AudioFile, right *AudioFile) int {
		return cmp.Or(
			compareTrackNumbers(left.Track, right.Track),
			strings.Compare(left.Title, right.Title),
			strings.Compare(left.Path, right.Path),
		)
	})

	return files
}

// compareTrackNumbers compares track strings numerically. When only one side parses, the parsed number sorts first so
// unparseable tracks land after every numeric one. When neither parses, it falls back to a plain string compare.
func compareTrackNumbers(left string, right string) int {
	leftTrack, leftErr := strconv.Atoi(strings.TrimSpace(left))
	rightTrack, rightErr := strconv.Atoi(strings.TrimSpace(right))

	switch {
	case leftErr != nil && rightErr != nil:
		return strings.Compare(left, right)
	case leftErr != nil:
		return 1
	case rightErr != nil:
		return -1
	}

	return cmp.Compare(leftTrack, rightTrack)
}

// sortArtistEntries sorts artist entries by name.
func sortArtistEntries(nodes []*ArtistEntry) {
	slices.SortFunc(nodes, func(left *ArtistEntry, right *ArtistEntry) int {
		return strings.Compare(left.Name, right.Name)
	})
}

// sortAlbumEntries sorts album entries by display name, then key.
func sortAlbumEntries(nodes []*AlbumEntry) {
	slices.SortFunc(nodes, func(left *AlbumEntry, right *AlbumEntry) int {
		return cmp.Or(
			strings.Compare(left.Name, right.Name),
			strings.Compare(left.Key, right.Key),
		)
	})
}
