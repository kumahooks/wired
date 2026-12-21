package terminal

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestQuerySequence(t *testing.T) {
	t.Parallel()

	graphicsQuery := ansi.KittyGraphics([]byte("AAAA"), "i=31", "s=1", "v=1", "a=q", "t=d", "f=24")

	// the graphics query carries a valid base64 1x1 RGB payload, followed by the pixel and cell size requests.
	assert.Equal(t, graphicsQuery+ansi.WindowOp(14)+ansi.WindowOp(16), QuerySequence())
	assert.Equal(t, ansi.WindowOp(14)+ansi.WindowOp(16), SizeQuerySequence())
	assert.NotContains(t, QuerySequence(), "owo")
}
