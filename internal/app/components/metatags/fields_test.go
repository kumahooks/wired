package metatags

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
)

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

			assert.Equal(t, test.want, singleValue(test.value))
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

			assert.Equal(t, test.want, splitValues(test.value))
		})
	}
}

func TestEditableFieldsMirrorTheDisplayRows(t *testing.T) {
	t.Parallel()

	fields, editOrder := editableFields(sampleMetatags())
	require.Len(t, fields, 10)
	require.Equal(t, []editFieldKey{
		titleFieldKey,
		albumFieldKey,
		artistFieldKey,
		albumArtistFieldKey,
		artistsFieldKey,
		trackNumberFieldKey,
		trackTotalFieldKey,
		dateFieldKey,
		labelFieldKey,
		genreFieldKey,
	}, editOrder)

	wantLabels := map[editFieldKey]string{
		titleFieldKey:       titleLabel,
		albumFieldKey:       albumLabel,
		artistFieldKey:      artistLabel,
		albumArtistFieldKey: albumArtistLabel,
		artistsFieldKey:     artistsLabel,
		trackNumberFieldKey: trackNumberLabel,
		trackTotalFieldKey:  trackTotalLabel,
		dateFieldKey:        dateLabel,
		labelFieldKey:       labelLabel,
		genreFieldKey:       genreLabel,
	}
	for _, key := range editOrder {
		assert.Equal(t, wantLabels[key], fields[key].label)
	}

	assert.Equal(t, trackCard, fields[titleFieldKey].card)
	assert.Equal(t, trackCard, fields[artistsFieldKey].card)
	assert.Equal(t, releaseCard, fields[trackNumberFieldKey].card)
	assert.Equal(t, releaseCard, fields[genreFieldKey].card)

	assert.Equal(t, trackNumberProperty, fields[trackNumberFieldKey].property)
	assert.Equal(t, digitsMask, fields[trackNumberFieldKey].mask)
	assert.Equal(t, "1", fields[trackNumberFieldKey].value)
	assert.Equal(t, trackTotalProperty, fields[trackTotalFieldKey].property)
	assert.Equal(t, digitsMask, fields[trackTotalFieldKey].mask)
	assert.Equal(t, "13", fields[trackTotalFieldKey].value)
	assert.Equal(t, dateProperty, fields[dateFieldKey].property)
	assert.Equal(t, dateMask, fields[dateFieldKey].mask)
	assert.Equal(t, "1992-02-12", fields[dateFieldKey].value)
	assert.Equal(t, "ambient; techno", fields[genreFieldKey].value)
}

func TestEditableFieldsSplitAnEmbeddedTrackTotal(t *testing.T) {
	t.Parallel()

	fields, _ := editableFields(audio.FileMetatags{
		"TRACKNUMBER": {"4/9"},
		"TRACKTOTAL":  {"12"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, "4", fields[trackNumberFieldKey].value, "the number field seeds from the number half")
	assert.Equal(
		t,
		"9",
		fields[trackTotalFieldKey].value,
		"the total field seeds from the embedded total, like the display row",
	)
	assert.True(t, fields[trackTotalFieldKey].totalEmbedded)
}

func TestEditableFieldsRespectTheMultiValuePolicy(t *testing.T) {
	t.Parallel()

	fields, _ := editableFields(audio.FileMetatags{
		"TITLE":   {"First", "Second"},
		"ARTISTS": {"First", "Second"},
		"GENRE":   {"ambient", "techno"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, singleValueKind, fields[titleFieldKey].kind)
	assert.Equal(t, "First", fields[titleFieldKey].value, "single-value fields seed from the first value")
	assert.Equal(t, multiValueKind, fields[artistsFieldKey].kind)
	assert.Equal(t, "First; Second", fields[artistsFieldKey].value)
	assert.Equal(t, multiValueKind, fields[genreFieldKey].kind)
	assert.Equal(t, "ambient; techno", fields[genreFieldKey].value)
}

func TestEditableFieldsUseTheTotalPropertyTheCardShows(t *testing.T) {
	t.Parallel()

	fields, _ := editableFields(audio.FileMetatags{
		"TITLE":       {"Alternate total"},
		"TRACKNUMBER": {"7"},
		"TOTALTRACKS": {"13"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, trackNumberProperty, fields[trackNumberFieldKey].property)
	assert.Equal(t, "7", fields[trackNumberFieldKey].value)
	assert.Equal(t, alternateTrackTotal, fields[trackTotalFieldKey].property)
	assert.Equal(t, "13", fields[trackTotalFieldKey].value)
}

func TestEditableFieldsSeedTheDateFromTheYearProperty(t *testing.T) {
	t.Parallel()

	fields, _ := editableFields(audio.FileMetatags{
		"TITLE": {"Year only"},
		"YEAR":  {"1992"},
	})

	require.Len(t, fields, 10)
	assert.Equal(t, dateProperty, fields[dateFieldKey].property)
	assert.Equal(t, dateKind, fields[dateFieldKey].kind)
	assert.Equal(t, dateMask, fields[dateFieldKey].mask)
	assert.Equal(t, "1992", fields[dateFieldKey].value)
}

func TestDateTargetProperty(t *testing.T) {
	t.Parallel()

	assert.Equal(t, yearProperty, dateTargetProperty("1992"))
	assert.Equal(t, dateProperty, dateTargetProperty("1992-02"))
	assert.Equal(t, dateProperty, dateTargetProperty("1992-02-12"))
	assert.Equal(t, dateProperty, dateTargetProperty("123"))
}

func TestEditableFieldsAndDisplayRowsResolveTheSameValue(t *testing.T) {
	t.Parallel()

	metatags := audio.FileMetatags{
		"TITLE":       {"First", "Second"},
		"TRACKNUMBER": {"1/13"},
		"DATE":        {"1992", "1993"},
	}

	trackRows, releaseRows := displayRows(metatags)
	fields, _ := editableFields(metatags)

	require.Len(t, fields, 10)
	require.Len(t, releaseRows, 5)
	assert.Equal(t, "First", fields[titleFieldKey].value, "single-value fields resolve the first value")
	assert.Equal(
		t,
		fields[titleFieldKey].value,
		trackRows[0].value,
		"a single-value row must display the value it edits",
	)
	assert.Equal(
		t,
		fields[trackNumberFieldKey].value,
		releaseRows[0].value,
		"the track number row must display the value it edits",
	)
	assert.Equal(
		t,
		fields[trackTotalFieldKey].value,
		releaseRows[1].value,
		"the track total row must display the value it edits",
	)
	assert.Equal(t, "1992", fields[dateFieldKey].value, "the date field resolves the first value")
	assert.Equal(t, fields[dateFieldKey].value, releaseRows[2].value, "the date row must display the value it edits")
}
