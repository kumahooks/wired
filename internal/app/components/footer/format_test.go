package footer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatVolumeIcon(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		percent  int
		nerdFont bool
		want     string
	}{
		{"muted nerd", 0, true, volumeIconMuted},
		{"low nerd", 1, true, volumeIconLow},
		{"low upper bound nerd", 50, true, volumeIconLow},
		{"high lower bound nerd", 51, true, volumeIconHigh},
		{"high nerd", 100, true, volumeIconHigh},
		{"muted portable", 0, false, volumeIconMutedASCII},
		{"low portable", 1, false, volumeIconLowASCII},
		{"low upper bound portable", 50, false, volumeIconLowASCII},
		{"high lower bound portable", 51, false, volumeIconHighASCII},
		{"high portable", 100, false, volumeIconHighASCII},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, formatVolumeIcon(test.percent, test.nerdFont), "percent=%d", test.percent)
		})
	}
}
