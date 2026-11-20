package terminal

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestQuerySequence(t *testing.T) {
	t.Parallel()

	graphicsQuery := ansi.KittyGraphics([]byte("AAAA"), "i=31", "s=1", "v=1", "a=q", "t=d", "f=24")

	// the graphics query carries a valid base64 1x1 RGB payload, followed by the pixel size request.
	assert.Equal(t, graphicsQuery+ansi.WindowOp(14), QuerySequence())
	assert.NotContains(t, QuerySequence(), "owo")
}
