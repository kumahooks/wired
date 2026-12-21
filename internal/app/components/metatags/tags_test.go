package metatags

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
		metatags   audio.FileMetatags
		wantNumber string
		wantTotal  string
	}{
		{
			name:       "bare number",
			metatags:   audio.FileMetatags{trackNumberProperty: {"7"}},
			wantNumber: "7",
		},
		{
			name:       "total property",
			metatags:   audio.FileMetatags{trackNumberProperty: {"1"}, trackTotalProperty: {"13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "embedded total",
			metatags:   audio.FileMetatags{trackNumberProperty: {"1/13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "alternate total property",
			metatags:   audio.FileMetatags{trackNumberProperty: {"1"}, alternateTrackTotal: {"13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "spaces around the slash",
			metatags:   audio.FileMetatags{trackNumberProperty: {"1 / 13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "empty embedded total falls back to the total property",
			metatags:   audio.FileMetatags{trackNumberProperty: {"1/"}, trackTotalProperty: {"13"}},
			wantNumber: "1",
			wantTotal:  "13",
		},
		{
			name:       "missing number keeps the total",
			metatags:   audio.FileMetatags{trackTotalProperty: {"13"}},
			wantNumber: "",
			wantTotal:  "13",
		},
		{
			name:       "missing number keeps the alternate total",
			metatags:   audio.FileMetatags{alternateTrackTotal: {"13"}},
			wantNumber: "",
			wantTotal:  "13",
		},
		{
			name:       "missing number keeps the embedded total",
			metatags:   audio.FileMetatags{trackNumberProperty: {"/13"}},
			wantNumber: "",
			wantTotal:  "13",
		},
		{
			name:       "non-numeric number",
			metatags:   audio.FileMetatags{trackNumberProperty: {"A1"}},
			wantNumber: "",
			wantTotal:  "",
		},
		{
			name:       "leading zeros are kept",
			metatags:   audio.FileMetatags{trackNumberProperty: {"0001"}, trackTotalProperty: {"0013"}},
			wantNumber: "0001",
			wantTotal:  "0013",
		},
		{
			name:       "number capped at four digits",
			metatags:   audio.FileMetatags{trackNumberProperty: {"12345"}},
			wantNumber: "1234",
		},
		{
			name:       "total capped at four digits",
			metatags:   audio.FileMetatags{trackNumberProperty: {"1"}, trackTotalProperty: {"99999"}},
			wantNumber: "1",
			wantTotal:  "9999",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, releaseRows := displayRows(test.metatags)
			assert.Len(t, releaseRows, 5)
			if len(releaseRows) != 5 {
				return
			}

			assert.Equal(t, tagRow{label: trackNumberLabel, value: test.wantNumber}, releaseRows[0])
			assert.Equal(t, tagRow{label: trackTotalLabel, value: test.wantTotal}, releaseRows[1])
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
			values: []string{strings.Repeat("a", maxTagFieldRunes+1)},
			want:   strings.Repeat("a", maxTagFieldRunes) + truncationText,
		},
		{
			name:   "a value at the cap is not truncated",
			values: []string{strings.Repeat("a", maxTagFieldRunes)},
			want:   strings.Repeat("a", maxTagFieldRunes),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, joinedValues(test.values))
		})
	}
}
