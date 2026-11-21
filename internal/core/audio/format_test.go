package audio

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatTrackLength(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "--", FormatTrackLength(0), "a zero length must render the missing placeholder")
	assert.Equal(t, "0:05", FormatTrackLength(5))
	assert.Equal(t, "3:42", FormatTrackLength(222))
	assert.Equal(t, "1:00:00", FormatTrackLength(3600))
	assert.Equal(t, "1:02:03", FormatTrackLength(3723))
}
