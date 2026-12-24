package musicbrainzapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
)

func sampleProposalMetadata() TrackMetadata {
	return TrackMetadata{
		Title:       "Xtal",
		Album:       "Selected Ambient Works 85-92",
		Artist:      "Aphex Twin",
		AlbumArtist: "Aphex Twin",
		Artists:     []string{"Aphex Twin", "Richard D. James"},
		TrackNumber: "1",
		TrackTotal:  "13",
		Date:        "1992-02-12",
		Label:       "Apollo",
		Genres:      []string{"ambient", "IDM"},
	}
}

func TestDiffsMapsEveryProposedField(t *testing.T) {
	t.Parallel()

	diffs := Diffs(audio.Metatags{}, sampleProposalMetadata())

	require.Len(t, diffs, 10)
	wantOrder := []metatagfields.FieldKey{
		metatagfields.TitleFieldKey,
		metatagfields.AlbumFieldKey,
		metatagfields.ArtistFieldKey,
		metatagfields.AlbumArtistFieldKey,
		metatagfields.ArtistsFieldKey,
		metatagfields.TrackNumberFieldKey,
		metatagfields.TrackTotalFieldKey,
		metatagfields.DateFieldKey,
		metatagfields.LabelFieldKey,
		metatagfields.GenreFieldKey,
	}
	wantValues := map[metatagfields.FieldKey]string{
		metatagfields.TitleFieldKey:       "Xtal",
		metatagfields.AlbumFieldKey:       "Selected Ambient Works 85-92",
		metatagfields.ArtistFieldKey:      "Aphex Twin",
		metatagfields.AlbumArtistFieldKey: "Aphex Twin",
		metatagfields.ArtistsFieldKey:     "Aphex Twin; Richard D. James",
		metatagfields.TrackNumberFieldKey: "1",
		metatagfields.TrackTotalFieldKey:  "13",
		metatagfields.DateFieldKey:        "1992-02-12",
		metatagfields.LabelFieldKey:       "Apollo",
		metatagfields.GenreFieldKey:       "ambient; IDM",
	}
	wantCards := map[metatagfields.FieldKey]metatagfields.Card{
		metatagfields.TitleFieldKey:       metatagfields.TrackCard,
		metatagfields.AlbumFieldKey:       metatagfields.TrackCard,
		metatagfields.ArtistFieldKey:      metatagfields.TrackCard,
		metatagfields.AlbumArtistFieldKey: metatagfields.TrackCard,
		metatagfields.ArtistsFieldKey:     metatagfields.TrackCard,
		metatagfields.TrackNumberFieldKey: metatagfields.ReleaseCard,
		metatagfields.TrackTotalFieldKey:  metatagfields.ReleaseCard,
		metatagfields.DateFieldKey:        metatagfields.ReleaseCard,
		metatagfields.LabelFieldKey:       metatagfields.ReleaseCard,
		metatagfields.GenreFieldKey:       metatagfields.ReleaseCard,
	}

	for position, fieldKey := range wantOrder {
		diff := diffs[position]
		assert.Equal(t, fieldKey, diff.Key)
		assert.Equal(t, wantCards[fieldKey], diff.Card)
		assert.Equal(t, wantValues[fieldKey], diff.NewValue)
		assert.Empty(t, diff.OldValue)
	}
}

func TestDiffsSkipsBlankUnchangedAndInvalidValues(t *testing.T) {
	t.Parallel()

	current := audio.Metatags{
		metatagfields.TitleProperty:  {"Xtal"},
		metatagfields.AlbumProperty:  {"Same Album"},
		metatagfields.ArtistProperty: {"Aphex Twin"},
	}
	metadata := TrackMetadata{
		Title:  "",
		Album:  "Same Album",
		Artist: "Different Artist",
		Date:   "1992-13-40",
		Label:  "   ",
		Genres: []string{"  "},
	}

	diffs := Diffs(current, metadata)

	require.Len(t, diffs, 1)
	assert.Equal(t, metatagfields.ArtistFieldKey, diffs[0].Key)
	assert.Equal(t, "Aphex Twin", diffs[0].OldValue)
	assert.Equal(t, "Different Artist", diffs[0].NewValue)
}

func TestProposedMetatagsCopiesArtistAndGenreSlices(t *testing.T) {
	t.Parallel()

	metadata := TrackMetadata{
		Artists: []string{"Aphex Twin"},
		Genres:  []string{"ambient"},
	}

	proposed := proposedMetatags(metadata)
	metadata.Artists[0] = "Mutated Artist"
	metadata.Genres[0] = "Mutated Genre"

	assert.Equal(t, []string{"Aphex Twin"}, proposed[metatagfields.ArtistsProperty])
	assert.Equal(t, []string{"ambient"}, proposed[metatagfields.GenreProperty])
}

func TestProposalHasChanges(t *testing.T) {
	t.Parallel()

	assert.True(t, Proposal{Metadata: sampleProposalMetadata()}.HasChanges())
	assert.False(t, Proposal{
		Metatags: audio.Metatags{
			metatagfields.TitleProperty:       {"Xtal"},
			metatagfields.AlbumProperty:       {"Selected Ambient Works 85-92"},
			metatagfields.ArtistProperty:      {"Aphex Twin"},
			metatagfields.AlbumArtistProperty: {"Aphex Twin"},
			metatagfields.ArtistsProperty:     {"Aphex Twin", "Richard D. James"},
			metatagfields.TrackNumberProperty: {"1"},
			metatagfields.TrackTotalProperty:  {"13"},
			metatagfields.DateProperty:        {"1992-02-12"},
			metatagfields.LabelProperty:       {"Apollo"},
			metatagfields.GenreProperty:       {"ambient", "IDM"},
		},
		Metadata: sampleProposalMetadata(),
	}.HasChanges())
}
