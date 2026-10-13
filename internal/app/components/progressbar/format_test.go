package progressbar

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormatPlaybackTime(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		duration time.Duration
		want     string
	}{
		{"zero", 0, "00:00"},
		{"negative", -5 * time.Second, "00:00"},
		{"seconds", 30 * time.Second, "00:30"},
		{"minute and seconds", 90 * time.Second, "01:30"},
		{"just under an hour", 59*time.Minute + 59*time.Second, "59:59"},
		{"exactly an hour", time.Hour, "1:00:00"},
		{"hour minute seconds", time.Hour + time.Minute + time.Second, "1:01:01"},
	} {
		assert.Equal(t, test.want, formatPlaybackTime(test.duration), "case=%s", test.name)
	}
}
