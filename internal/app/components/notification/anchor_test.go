package notification

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnchorsStackBottomRightByOwnWidth(t *testing.T) {
	t.Parallel()

	model := New()
	model.PushNotification("tiny")
	tallMessage := "a considerably longer notification message"
	model.PushNotification(tallMessage)

	windowWidth := 40
	windowHeight := 24

	layers := model.Anchors(windowWidth, windowHeight)

	require.Len(t, layers, 2)

	tinyLayer, tallLayer := layers[0], layers[1]
	tinyWidth, tinyHeight := lipgloss.Size(tinyLayer.GetContent())
	tallWidth, tallHeight := lipgloss.Size(tallLayer.GetContent())

	// Each card occupies the cells it covers and nothing else.
	assert.Equal(t, tinyWidth, tinyLayer.Width(), "the tiny card's layer should be its own width")
	assert.Equal(t, tallWidth, tallLayer.Width(), "the tall card's layer should be its own width")

	// Both cards pin to the right edge, inset by the screen padding.
	assert.Equal(t, windowWidth-tinyWidth-screenPaddingWidth, tinyLayer.GetX())
	assert.Equal(t, windowWidth-tallWidth-screenPaddingWidth, tallLayer.GetX())

	// Cards stack from the bottom up, the first pushed card on top, lifted by the screen padding.
	totalHeight := tinyHeight + tallHeight
	assert.Equal(t, windowHeight-totalHeight, tinyLayer.GetY())
	assert.Equal(t, windowHeight-totalHeight+tinyHeight, tallLayer.GetY())

	assert.Equal(t, zIndex, tinyLayer.GetZ())
	assert.Equal(t, zIndex, tallLayer.GetZ())
}

func TestAnchorsEmptyQueueReturnsNoLayers(t *testing.T) {
	t.Parallel()

	assert.Empty(t, New().Anchors(80, 24))
}
