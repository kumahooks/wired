package ui

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFadeToward(t *testing.T) {
	t.Parallel()

	red := color.RGBA{R: 255, A: 0xff}
	blue := color.RGBA{B: 255, A: 0xff}

	tests := []struct {
		name   string
		from   color.Color
		to     color.Color
		factor float64
		want   color.Color
	}{
		{
			name:   "factor zero returns from",
			from:   red,
			to:     blue,
			factor: 0,
			want:   red,
		},
		{
			name:   "factor one returns to",
			from:   red,
			to:     blue,
			factor: 1,
			want:   blue,
		},
		{
			name:   "midpoint mixes each channel",
			from:   color.RGBA{R: 255, A: 0xff},
			to:     color.RGBA{R: 0, A: 0xff},
			factor: 0.5,
			want:   color.RGBA{R: 127, G: 0, B: 0, A: 0xff},
		},
		{
			name:   "nil from is returned unchanged",
			from:   nil,
			to:     blue,
			factor: 0.5,
			want:   nil,
		},
		{
			name:   "nil to is returned unchanged",
			from:   red,
			to:     nil,
			factor: 0.5,
			want:   red,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := fadeToward(test.from, test.to, test.factor)
			assert.Equal(t, test.want, got)
		})
	}
}
