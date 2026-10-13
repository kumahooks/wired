package footer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatVolumeIcon(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		percent int
		want    string
	}{
		{0, volumeIconMuted},
		{1, volumeIconLow},
		{50, volumeIconLow},
		{51, volumeIconHigh},
		{100, volumeIconHigh},
	} {
		assert.Equal(t, test.want, formatVolumeIcon(test.percent), "percent=%d", test.percent)
	}
}
