package terminal

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeGraphics(t *testing.T) {
	t.Parallel()

	source := image.NewRGBA(image.Rect(0, 0, 4, 4))
	raw, err := EncodeGraphics(source, 7, 2, 2)

	require.NoError(t, err)
	assert.NotEmpty(t, raw)
}

func TestEncodeGraphicsRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	_, err := EncodeGraphics(nil, 7, 2, 2)
	assert.Error(t, err)

	_, err = EncodeGraphics(image.NewRGBA(image.Rect(0, 0, 4, 4)), 0, 2, 2)
	assert.Error(t, err)

	_, err = EncodeGraphics(image.NewRGBA(image.Rect(0, 0, 0, 0)), 7, 2, 2)
	assert.Error(t, err)

	_, err = EncodeGraphics(image.NewRGBA(image.Rect(0, 0, 4, 4)), 7, 0, 2)
	assert.Error(t, err)
}

func TestDeleteGraphics(t *testing.T) {
	t.Parallel()

	raw := DeleteGraphics([]int{41, 0, 42})

	assert.Contains(t, raw, "i=41")
	assert.Contains(t, raw, "i=42")
	assert.Contains(t, raw, "d=I")
}
