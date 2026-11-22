package cover

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fillImage returns a solid color image of the given size.
func fillImage(width int, height int, fill color.Color) *image.RGBA {
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, fill)
		}
	}

	return picture
}

func TestThumbnailBoundsToCap(t *testing.T) {
	t.Parallel()

	source := fillImage(1024, 512, color.White)
	thumbnail := Thumbnail(source)

	require.NotNil(t, thumbnail)
	assert.Equal(t, thumbnailDimension, thumbnail.Bounds().Dx())
	assert.Equal(t, thumbnailDimension/2, thumbnail.Bounds().Dy())
}

func TestThumbnailKeepsSmallImage(t *testing.T) {
	t.Parallel()

	source := fillImage(8, 8, color.White)
	assert.Same(t, source, Thumbnail(source))
	assert.Nil(t, Thumbnail(nil))
}

func TestFitPadsTopAligned(t *testing.T) {
	t.Parallel()

	source := fillImage(10, 5, color.RGBA{R: 0xff, A: 0xff})
	fitted := Fit(source, 20, 20)

	require.NotNil(t, fitted)
	assert.Equal(t, image.Rect(0, 0, 20, 20), fitted.Bounds())
	assert.Equal(t, uint8(0xff), fitted.At(0, 0).(color.RGBA).A, "the scaled image starts at the top")
	assert.Equal(t, uint8(0), fitted.At(0, 19).(color.RGBA).A, "the padding below the image stays transparent")
}

func TestFitRejectsInvalidBounds(t *testing.T) {
	t.Parallel()

	source := fillImage(4, 4, color.White)
	assert.Nil(t, Fit(source, 0, 10))
	assert.Nil(t, Fit(source, 10, 0))
	assert.Nil(t, Fit(nil, 10, 10))
}

func TestFitRejectsOverBudget(t *testing.T) {
	t.Parallel()

	source := fillImage(4, 4, color.White)
	assert.Nil(t, Fit(source, 2048, 2048), "a bitmap over the pixel budget is rejected")
}

func TestFitRejectsEmptyImage(t *testing.T) {
	t.Parallel()

	assert.Nil(t, Fit(image.NewRGBA(image.Rect(0, 0, 0, 0)), 10, 10))
}
