package cover

import (
	"image"

	xdraw "golang.org/x/image/draw"
)

// thumbnailDimension is the largest cached cover width or height, in pixels.
const thumbnailDimension = 256

// maxFitPixels is the largest bitmap the terminal transmit path may allocate, in pixels.
const maxFitPixels = 1 << 20

// Thumbnail bounds a decoded cover to the cached thumbnail size.
func Thumbnail(source image.Image) image.Image {
	if source == nil {
		return nil
	}

	bounds := source.Bounds()
	sourceWidth, sourceHeight := bounds.Dx(), bounds.Dy()
	if sourceWidth <= thumbnailDimension && sourceHeight <= thumbnailDimension {
		return source
	}

	scale := min(
		float64(thumbnailDimension)/float64(sourceWidth),
		float64(thumbnailDimension)/float64(sourceHeight),
	)
	targetWidth := max(int(float64(sourceWidth)*scale), 1)
	targetHeight := max(int(float64(sourceHeight)*scale), 1)

	thumbnail := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	xdraw.CatmullRom.Scale(thumbnail, thumbnail.Bounds(), source, bounds, xdraw.Src, nil)

	return thumbnail
}

// Fit scales the cover to fit the given pixel bounds and pads it to the exact bounds, top aligned.
func Fit(source image.Image, maxWidth int, maxHeight int) image.Image {
	if source == nil || maxWidth <= 0 || maxHeight <= 0 {
		return nil
	}
	if int64(maxWidth)*int64(maxHeight) > maxFitPixels {
		return nil
	}

	bounds := source.Bounds()
	sourceWidth, sourceHeight := bounds.Dx(), bounds.Dy()
	if sourceWidth == 0 || sourceHeight == 0 {
		return nil
	}

	scale := min(
		float64(maxWidth)/float64(sourceWidth),
		float64(maxHeight)/float64(sourceHeight),
	)
	targetWidth := max(int(float64(sourceWidth)*scale), 1)
	targetHeight := max(int(float64(sourceHeight)*scale), 1)

	canvas := image.NewRGBA(image.Rect(0, 0, maxWidth, maxHeight))
	targetBounds := image.Rect((maxWidth-targetWidth)/2, 0, (maxWidth+targetWidth)/2, targetHeight)
	xdraw.CatmullRom.Scale(canvas, targetBounds, source, bounds, xdraw.Src, nil)

	return canvas
}
