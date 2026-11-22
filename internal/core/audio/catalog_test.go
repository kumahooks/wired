package audio

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedCatalogLibrary returns a library whose files cover: fully tagged files, a file missing its album tag, a file
// missing its artist tag, and a file missing both.
func seedCatalogLibrary() *Library {
	library := NewLibrary()
	library.File = map[string]*AudioFile{
		"/m/a1-alb1-t2.flac": {
			Path:   "/m/a1-alb1-t2.flac",
			Title:  "Song Two",
			Artist: "Autechre",
			Album:  "Amber",
			Track:  "2",
		},
		"/m/a1-alb1-t10.flac": {
			Path:   "/m/a1-alb1-t10.flac",
			Title:  "Song Ten",
			Artist: "Autechre",
			Album:  "Amber",
			Track:  "10",
		},
		"/m/a1-alb1-t1.flac": {
			Path:   "/m/a1-alb1-t1.flac",
			Title:  "Song One",
			Artist: "Autechre",
			Album:  "Amber",
			Track:  "1",
		},
		"/m/a1-alb2-t1.flac": {
			Path:   "/m/a1-alb2-t1.flac",
			Title:  "Incunabula Song",
			Artist: "Autechre",
			Album:  "Incunabula",
			Track:  "1",
		},
		"/m/a2-alb1-t1.flac": {
			Path:   "/m/a2-alb1-t1.flac",
			Title:  "Bôa Song",
			Artist: "bôa",
			Album:  "Twilight",
			Track:  "1",
		},
		"/m/a1-noalbum.flac":       {Path: "/m/a1-noalbum.flac", Title: "Single", Artist: "Autechre"},
		"/m/noartist-noalbum.flac": {Path: "/m/noartist-noalbum.flac", Title: "Orphan"},
	}

	return library
}

func TestBuildCatalogEmptyLibrary(t *testing.T) {
	t.Parallel()

	catalog := BuildCatalog(NewLibrary())
	assert.Empty(t, catalog.Artists)
	assert.Empty(t, catalog.Albums)

	catalog = BuildCatalog(nil)
	assert.Empty(t, catalog.Artists)
	assert.Empty(t, catalog.Albums)
}

func TestBuildCatalogSortsArtistsAndAlbums(t *testing.T) {
	t.Parallel()

	catalog := BuildCatalog(seedCatalogLibrary())

	artistNames := make([]string, 0, len(catalog.Artists))
	for _, artist := range catalog.Artists {
		artistNames = append(artistNames, artist.Name)
	}
	// the unknown artist's name starts with a parenthesis, which sorts before letters.
	assert.Equal(t, []string{unknownArtistName, "Autechre", "bôa"}, artistNames, "artists must sort by name")

	autechreAlbumNames := make([]string, 0, len(catalog.Artists[1].Albums))
	for _, album := range catalog.Artists[1].Albums {
		autechreAlbumNames = append(autechreAlbumNames, album.Name)
	}
	// "(unknown album)" sorts before the lettered album names for the same reason.
	assert.Equal(
		t,
		[]string{unknownAlbumName, "Amber", "Incunabula"},
		autechreAlbumNames,
		"albums must sort by display name",
	)

	albumNames := make([]string, 0, len(catalog.Albums))
	for _, album := range catalog.Albums {
		albumNames = append(albumNames, album.Name)
	}
	assert.True(t, slices.IsSorted(albumNames), "the flat album list must be sorted")
}

func TestBuildCatalogSortsFilesNumericallyByTrack(t *testing.T) {
	t.Parallel()

	catalog := BuildCatalog(seedCatalogLibrary())
	amber := catalog.Artists[1].Albums[1]
	require.Equal(t, "Amber", amber.Name)

	trackTitles := make([]string, 0, len(amber.Files))
	for _, file := range amber.Files {
		trackTitles = append(trackTitles, file.Title)
	}

	// track numbers compare numerically, so "10" comes after "2" instead of between "1" and "2".
	assert.Equal(t, []string{"Song One", "Song Two", "Song Ten"}, trackTitles)
}

func TestAlbumEntryTrackPathsEqual(t *testing.T) {
	t.Parallel()

	catalog := BuildCatalog(seedCatalogLibrary())
	amber := catalog.Artists[1].Albums[1]
	require.Equal(t, "Amber", amber.Name)

	trackPaths := amber.TrackPaths()
	assert.True(t, amber.TrackPathsEqual(trackPaths))
	assert.False(t, amber.TrackPathsEqual(trackPaths[:len(trackPaths)-1]))
	assert.False(t, amber.TrackPathsEqual(append(slices.Clone(trackPaths), "/m/extra.flac")))
	assert.False(t, (*AlbumEntry)(nil).TrackPathsEqual(nil))
}

func TestBuildCatalogBucketsUnknownTags(t *testing.T) {
	t.Parallel()

	catalog := BuildCatalog(seedCatalogLibrary())

	// Autechre's untagged album file lands in the artist's "(unknown album)" node.
	autechre := catalog.Artists[1]
	require.Len(t, autechre.Albums, 3)
	unknownAlbum := autechre.Albums[0]
	assert.Equal(t, unknownAlbumName, unknownAlbum.Name)
	assert.Equal(t, "Single", unknownAlbum.Files[0].Title)

	// the orphan file lands under the unknown artist's single unknown album.
	orphan := catalog.Artists[0]
	require.Len(t, orphan.Albums, 1)
	assert.Equal(t, unknownAlbumName, orphan.Albums[0].Name)
	require.Len(t, orphan.Albums[0].Files, 1)
	assert.Equal(t, "Orphan", orphan.Albums[0].Files[0].Title)
}

func TestBuildCatalogKeyFormat(t *testing.T) {
	t.Parallel()

	catalog := BuildCatalog(seedCatalogLibrary())

	seenArtistKeys := map[string]bool{}
	for _, artist := range catalog.Artists {
		require.NotContains(t, seenArtistKeys, artist.Key)
		seenArtistKeys[artist.Key] = true
	}

	// an album key is the artist key plus its album name, joined by the albumKeySeparator.
	for _, album := range catalog.Albums {
		artistName, albumName, found := strings.Cut(album.Key, albumKeySeparator)
		require.True(t, found, "album keys must carry the albumKeySeparator")
		require.NotEmpty(t, artistName)
		require.Equal(t, album.Name, albumName)
	}
}

func TestBuildCatalogIsDeterministic(t *testing.T) {
	t.Parallel()

	// the build iterates maps, so determinism relies on every comparator being a total order. two builds of the same
	// library must yield identical artist, album, and file sequences.
	firstTree := BuildCatalog(seedCatalogLibrary())
	secondTree := BuildCatalog(seedCatalogLibrary())

	assert.Equal(t, firstTree.Artists, secondTree.Artists, "artists must build deterministically")
	assert.Equal(t, firstTree.Albums, secondTree.Albums, "albums must build deterministically")
}

func TestBuildCatalogSeparatesSharedAlbumNames(t *testing.T) {
	t.Parallel()

	// two artists owning identically named albums must yield distinct album entries and distinct keys.
	library := NewLibrary()
	library.File = map[string]*AudioFile{
		"/m/a1-live.flac": {Path: "/m/a1-live.flac", Title: "One", Artist: "Autechre", Album: "Live"},
		"/m/a2-live.flac": {Path: "/m/a2-live.flac", Title: "Two", Artist: "bôa", Album: "Live"},
	}

	catalog := BuildCatalog(library)
	require.Len(t, catalog.Albums, 2, "identically named albums under different artists must not merge")

	keys := make(map[string]bool, len(catalog.Albums))
	for _, album := range catalog.Albums {
		require.NotContains(t, keys, album.Key, "album keys must be distinct across artists")
		keys[album.Key] = true
	}

	autechre := catalog.Artists[0]
	bôa := catalog.Artists[1]
	assert.Len(t, autechre.Albums, 1, "each artist must own its own album node")
	assert.Len(t, bôa.Albums, 1)
	assert.NotSame(t, autechre.Albums[0], bôa.Albums[0])
}

func TestBuildCatalogSkipsNilFiles(t *testing.T) {
	t.Parallel()

	library := NewLibrary()
	library.File = map[string]*AudioFile{
		"/m/nil.flac":        nil,
		"/m/a1-alb1-t1.flac": {Path: "/m/a1-alb1-t1.flac", Title: "Song", Artist: "Autechre", Album: "Amber"},
	}

	catalog := BuildCatalog(library)
	require.Len(t, catalog.Artists, 1)
	assert.Equal(t, "Autechre", catalog.Artists[0].Name)
}

func TestBuildCatalogSortsFilesByPathTiebreak(t *testing.T) {
	t.Parallel()

	// files sharing track and title tiebreak on their path.
	library := NewLibrary()
	library.File = map[string]*AudioFile{
		"/m/b.flac": {Path: "/m/b.flac", Title: "Song", Artist: "Autechre", Album: "Amber", Track: "1"},
		"/m/a.flac": {Path: "/m/a.flac", Title: "Song", Artist: "Autechre", Album: "Amber", Track: "1"},
	}

	catalog := BuildCatalog(library)
	files := catalog.Albums[0].Files
	require.Len(t, files, 2)
	assert.Equal(t, "/m/a.flac", files[0].Path)
	assert.Equal(t, "/m/b.flac", files[1].Path)
}

func TestBuildCatalogSortsUnparseableTracksAfterNumericOnes(t *testing.T) {
	t.Parallel()

	// tracks that fail to parse sort after every numeric track, keeping the comparator's order deterministic.
	library := NewLibrary()
	library.File = map[string]*AudioFile{
		"/m/t10.flac": {Path: "/m/t10.flac", Title: "Ten", Artist: "Autechre", Album: "Amber", Track: "10"},
		"/m/tx.flac":  {Path: "/m/tx.flac", Title: "Vinyl B", Artist: "Autechre", Album: "Amber", Track: "B2"},
		"/m/t2.flac":  {Path: "/m/t2.flac", Title: "Two", Artist: "Autechre", Album: "Amber", Track: "2"},
		"/m/ta.flac":  {Path: "/m/ta.flac", Title: "Vinyl A", Artist: "Autechre", Album: "Amber", Track: "A1"},
	}

	catalog := BuildCatalog(library)
	titles := make([]string, 0, len(catalog.Albums[0].Files))
	for _, file := range catalog.Albums[0].Files {
		titles = append(titles, file.Title)
	}

	assert.Equal(t, []string{"Two", "Ten", "Vinyl A", "Vinyl B"}, titles)
}

func TestBuildCatalogSharesFilePointers(t *testing.T) {
	t.Parallel()

	library := seedCatalogLibrary()
	catalog := BuildCatalog(library)

	catalog.Artists[1].Albums[1].Files[0].Title = "mutated"
	assert.Equal(
		t,
		"mutated",
		library.File["/m/a1-alb1-t1.flac"].Title,
		"the catalog must reference the library's file pointers",
	)
}
