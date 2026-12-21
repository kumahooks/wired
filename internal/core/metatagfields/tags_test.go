package metatagfields

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"wired/internal/core/audio"
)

func TestDisplayRowsSeparatesTrackNumberAndTotal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		metatags   audio.Metatags
		wantNumber string
		wantTotal  string
	}{
		{
			name:       "bare number",
			metatags:   audio.Metatags{TrackNumberProperty: {"7"}},
			wantNumber: "7",
		},
		{
			name:       "total property",
			metatags:   audio.Metatags{TrackNumberProperty: {"1"}, TrackTotalProperty: {"13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "embedded total",
			metatags:   audio.Metatags{TrackNumberProperty: {"1/13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "alternate total property",
			metatags:   audio.Metatags{TrackNumberProperty: {"1"}, AlternateTrackTotal: {"13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "spaces around the slash",
			metatags:   audio.Metatags{TrackNumberProperty: {"1 / 13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "empty embedded total falls back to the total property",
			metatags:   audio.Metatags{TrackNumberProperty: {"1/"}, TrackTotalProperty: {"13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "missing number keeps the total",
			metatags:   audio.Metatags{TrackTotalProperty: {"13"}},
			wantNumber: "",
			wantTotal:  "13",
		},
		{
			name:       "missing number keeps the alternate total",
			metatags:   audio.Metatags{AlternateTrackTotal: {"13"}},
			wantNumber: "",
			wantTotal:  "13",
		},
		{
			name:       "missing number keeps the embedded total",
			metatags:   audio.Metatags{TrackNumberProperty: {"/13"}},
			wantNumber: "",
			wantTotal:  "13",
		},
		{
			name:       "non-numeric number",
			metatags:   audio.Metatags{TrackNumberProperty: {"A1"}},
			wantNumber: "",
			wantTotal:  "",
		},
		{
			name:       "leading zeros are kept",
			metatags:   audio.Metatags{TrackNumberProperty: {"0001"}, TrackTotalProperty: {"0013"}},
			wantNumber: "0001",
			wantTotal:  "0013",
		},
		{
			name:       "number capped at four digits",
			metatags:   audio.Metatags{TrackNumberProperty: {"12345"}},
			wantNumber: "1234",
		},
		{
			name:       "total capped at four digits",
			metatags:   audio.Metatags{TrackNumberProperty: {"1"}, TrackTotalProperty: {"99999"}},
			wantNumber: "1",
			wantTotal:  "9999",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, releaseRows := DisplayRows(test.metatags)
			assert.Len(t, releaseRows, 5)
			if len(releaseRows) != 5 {
				return
			}

			assert.Equal(t, Row{Label: TrackNumberLabel, Value: test.wantNumber}, releaseRows[0])
			assert.Equal(t, Row{Label: TrackTotalLabel, Value: test.wantTotal}, releaseRows[1])
		})
	}
}

func TestJoinedValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values []string
		want   string
	}{
		{
			name:   "empty values are dropped",
			values: []string{"", "  ", "ambient", "techno"},
			want:   "ambient; techno",
		},
		{
			name:   "values are sanitized before joining",
			values: []string{"\x1b[31mambient\x1b[0m", "left\u202eright"},
			want:   "ambient; left right",
		},
		{
			name:   "the cap appends the truncation suffix",
			values: []string{strings.Repeat("a", MaxTagFieldRunes+1)},
			want:   strings.Repeat("a", MaxTagFieldRunes) + TruncationText,
		},
		{
			name:   "a value at the cap is not truncated",
			values: []string{strings.Repeat("a", MaxTagFieldRunes)},
			want:   strings.Repeat("a", MaxTagFieldRunes),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, joinedValues(test.values))
		})
	}
}
