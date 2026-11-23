package metatags

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"wired/internal/core/audio"
)

func TestFormatTrackNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		metatags audio.FileMetatags
		want     string
	}{
		{
			name:     "bare number",
			metatags: audio.FileMetatags{trackNumberProperty: {"7"}},
			want:     "7",
		},
		{
			name:     "total property",
			metatags: audio.FileMetatags{trackNumberProperty: {"1"}, trackTotalProperty: {"13"}},
			want:     "1/13",
		},
		{
			name:     "embedded total",
			metatags: audio.FileMetatags{trackNumberProperty: {"1/13"}},
			want:     "1/13",
		},
		{
			name:     "alternate total property",
			metatags: audio.FileMetatags{trackNumberProperty: {"1"}, alternateTrackTotal: {"13"}},
			want:     "1/13",
		},
		{
			name:     "spaces around the slash",
			metatags: audio.FileMetatags{trackNumberProperty: {"1 / 13"}},
			want:     "1/13",
		},
		{
			name:     "empty embedded total falls back to the total property",
			metatags: audio.FileMetatags{trackNumberProperty: {"1/"}, trackTotalProperty: {"13"}},
			want:     "1/13",
		},
		{
			name:     "missing number",
			metatags: audio.FileMetatags{trackTotalProperty: {"13"}},
			want:     "",
		},
		{
			name:     "non-numeric number",
			metatags: audio.FileMetatags{trackNumberProperty: {"A1"}},
			want:     "",
		},
		{
			name:     "leading zeros are kept",
			metatags: audio.FileMetatags{trackNumberProperty: {"0001"}, trackTotalProperty: {"0013"}},
			want:     "0001/0013",
		},
		{
			name:     "number capped at four digits",
			metatags: audio.FileMetatags{trackNumberProperty: {"12345"}},
			want:     "1234",
		},
		{
			name:     "total capped at four digits",
			metatags: audio.FileMetatags{trackNumberProperty: {"1"}, trackTotalProperty: {"99999"}},
			want:     "1/9999",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, formatTrackNumber(test.metatags))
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
