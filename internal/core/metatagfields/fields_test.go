package metatagfields

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
)

// sampleMetatags returns a representative tag set for the field tests.
func sampleMetatags() audio.Metatags {
	return audio.Metatags{
		"TITLE":       {"Xtal"},
		"ALBUM":       {"Selected Ambient Works 85-92"},
		"ARTIST":      {"Aphex Twin"},
		"ALBUMARTIST": {"Aphex Twin"},
		"ARTISTS":     {"Aphex Twin", "Richard D. James"},
		"TRACKNUMBER": {"1"},
		"TRACKTOTAL":  {"13"},
		"DATE":        {"1992-02-12"},
		"LABEL":       {"Apollo"},
		"GENRE":       {"ambient", "techno"},
		"DISCNUMBER":  {"1"},
		"COMMENT":     {"a comment that must not render"},
	}
}

func TestSingleValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{name: "value", value: "ambient", want: []string{"ambient"}},
		{name: "value is trimmed", value: "  ambient  ", want: []string{"ambient"}},
		{name: "semicolons are kept", value: "ambient; techno", want: []string{"ambient; techno"}},
		{name: "empty input removes the property", value: "", want: nil},
		{name: "whitespace input removes the property", value: "   ", want: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, SingleValue(test.value))
		})
	}
}

func TestSplitValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{name: "single value", value: "ambient", want: []string{"ambient"}},
		{name: "multiple values", value: "ambient; techno", want: []string{"ambient", "techno"}},
		{name: "values are trimmed", value: " ambient ;  techno  ", want: []string{"ambient", "techno"}},
		{name: "empty values are dropped", value: "ambient;;techno;", want: []string{"ambient", "techno"}},
		{name: "empty input removes the property", value: "", want: nil},
		{name: "whitespace input removes the property", value: "   ", want: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, SplitValues(test.value))
		})
	}
}

func TestEditableFieldsMirrorTheDisplayRows(t *testing.T) {
	t.Parallel()

	fields, editOrder := EditableFields(sampleMetatags())
	require.Len(t, fields, 10)
	require.Equal(t, []FieldKey{
		TitleFieldKey,
		AlbumFieldKey,
		ArtistFieldKey,
		AlbumArtistFieldKey,
		ArtistsFieldKey,
		TrackNumberFieldKey,
		TrackTotalFieldKey,
		DateFieldKey,
		LabelFieldKey,
		GenreFieldKey,
	}, editOrder)

	wantLabels := map[FieldKey]string{
		TitleFieldKey:       TitleLabel,
		AlbumFieldKey:       AlbumLabel,
		ArtistFieldKey:      ArtistLabel,
		AlbumArtistFieldKey: AlbumArtistLabel,
		ArtistsFieldKey:     ArtistsLabel,
		TrackNumberFieldKey: TrackNumberLabel,
		TrackTotalFieldKey:  TrackTotalLabel,
		DateFieldKey:        DateLabel,
		LabelFieldKey:       LabelLabel,
		GenreFieldKey:       GenreLabel,
	}
	for _, key := range editOrder {
		assert.Equal(t, wantLabels[key], fields[key].Label)
	}

	assert.Equal(t, TrackCard, fields[TitleFieldKey].Card)
	assert.Equal(t, TrackCard, fields[ArtistsFieldKey].Card)
	assert.Equal(t, ReleaseCard, fields[TrackNumberFieldKey].Card)
	assert.Equal(t, ReleaseCard, fields[GenreFieldKey].Card)

	assert.Equal(t, TrackNumberProperty, fields[TrackNumberFieldKey].Property)
	assert.Equal(t, DigitsMask, fields[TrackNumberFieldKey].Mask)
	assert.Equal(t, "1", fields[TrackNumberFieldKey].Value)
	assert.Equal(t, TrackTotalProperty, fields[TrackTotalFieldKey].Property)
	assert.Equal(t, DigitsMask, fields[TrackTotalFieldKey].Mask)
	assert.Equal(t, "13", fields[TrackTotalFieldKey].Value)
	assert.Equal(t, DateProperty, fields[DateFieldKey].Property)
	assert.Equal(t, DateMask, fields[DateFieldKey].Mask)
	assert.Equal(t, "1992-02-12", fields[DateFieldKey].Value)
	assert.Equal(t, "ambient; techno", fields[GenreFieldKey].Value)
}

func TestEditableFieldsSplitAnEmbeddedTrackTotal(t *testing.T) {
	t.Parallel()

	fields, _ := EditableFields(audio.Metatags{
		"TRACKNUMBER": {"4/9"},
		"TRACKTOTAL":  {"12"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, "4", fields[TrackNumberFieldKey].Value, "the number field seeds from the number half")
	assert.Equal(
		t,
		"9",
		fields[TrackTotalFieldKey].Value,
		"the total field seeds from the embedded total, like the display row",
	)
	assert.True(t, fields[TrackTotalFieldKey].TotalEmbedded)
}

func TestEditableFieldsRespectTheMultiValuePolicy(t *testing.T) {
	t.Parallel()

	fields, _ := EditableFields(audio.Metatags{
		"TITLE":   {"First", "Second"},
		"ARTISTS": {"First", "Second"},
		"GENRE":   {"ambient", "techno"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, SingleValueKind, fields[TitleFieldKey].Kind)
	assert.Equal(t, "First", fields[TitleFieldKey].Value, "single-value fields seed from the first value")
	assert.Equal(t, MultiValueKind, fields[ArtistsFieldKey].Kind)
	assert.Equal(t, "First; Second", fields[ArtistsFieldKey].Value)
	assert.Equal(t, MultiValueKind, fields[GenreFieldKey].Kind)
	assert.Equal(t, "ambient; techno", fields[GenreFieldKey].Value)
}

func TestEditableFieldsUseTheTotalPropertyTheCardShows(t *testing.T) {
	t.Parallel()

	fields, _ := EditableFields(audio.Metatags{
		"TITLE":       {"Alternate total"},
		"TRACKNUMBER": {"7"},
		"TOTALTRACKS": {"13"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, TrackNumberProperty, fields[TrackNumberFieldKey].Property)
	assert.Equal(t, "7", fields[TrackNumberFieldKey].Value)
	assert.Equal(t, AlternateTrackTotal, fields[TrackTotalFieldKey].Property)
	assert.Equal(t, "13", fields[TrackTotalFieldKey].Value)
}

func TestEditableFieldsSeedTheDateFromTheYearProperty(t *testing.T) {
	t.Parallel()

	fields, _ := EditableFields(audio.Metatags{
		"TITLE": {"Year only"},
		"YEAR":  {"1992"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, DateProperty, fields[DateFieldKey].Property)
	assert.Equal(t, DateKind, fields[DateFieldKey].Kind)
	assert.Equal(t, DateMask, fields[DateFieldKey].Mask)
	assert.Equal(t, "1992", fields[DateFieldKey].Value)
}

func TestDateTargetProperty(t *testing.T) {
	t.Parallel()

	assert.Equal(t, YearProperty, DateTargetProperty("1992"))
	assert.Equal(t, DateProperty, DateTargetProperty("1992-02"))
	assert.Equal(t, DateProperty, DateTargetProperty("1992-02-12"))
	assert.Equal(t, DateProperty, DateTargetProperty("123"))
}

func TestEditableFieldsAndDisplayRowsResolveTheSameValue(t *testing.T) {
	t.Parallel()

	metatags := audio.Metatags{
		"TITLE":       {"First", "Second"},
		"TRACKNUMBER": {"1/13"},
		"DATE":        {"1992", "1993"},
	}

	trackRows, releaseRows := DisplayRows(metatags)
	fields, _ := EditableFields(metatags)

	require.Len(t, fields, 10)
	require.Len(t, releaseRows, 5)
	assert.Equal(t, "First", fields[TitleFieldKey].Value, "single-value fields resolve the first value")
	assert.Equal(
		t,
		fields[TitleFieldKey].Value,
		trackRows[0].Value,
		"a single-value row must display the value it edits",
	)
	assert.Equal(
		t,
		fields[TrackNumberFieldKey].Value,
		releaseRows[0].Value,
		"the track number row must display the value it edits",
	)
	assert.Equal(
		t,
		fields[TrackTotalFieldKey].Value,
		releaseRows[1].Value,
		"the track total row must display the value it edits",
	)
	assert.Equal(t, "1992", fields[DateFieldKey].Value, "the date field resolves the first value")
	assert.Equal(t, fields[DateFieldKey].Value, releaseRows[2].Value, "the date row must display the value it edits")
}
