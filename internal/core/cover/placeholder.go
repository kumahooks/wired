package cover

import (
	"bytes"
	"image"
	"image/jpeg"
	"sync"

	"wired/internal/core/assets"
)

// Placeholder returns the embedded placeholder cover, or nil when the asset cannot be decoded.
func Placeholder() image.Image {
	return placeholder()
}

// placeholder decodes the embedded placeholder cover once per process.
var placeholder = sync.OnceValue(func() image.Image {
	decoded, err := jpeg.Decode(bytes.NewReader(assets.PlaceholderJPEG))
	if err != nil {
		return nil
	}

	return decoded
})
