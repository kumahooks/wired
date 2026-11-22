package terminal

import (
	"bytes"
	"fmt"
	"image"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

// EncodeGraphics encodes an image as a Kitty graphics transmit-and-place payload fitted to the given cell rectangle.
func EncodeGraphics(source image.Image, imageID int, columns int, rows int) (string, error) {
	if source == nil {
		return "", fmt.Errorf("[terminal:EncodeGraphics] nil source image")
	}
	if imageID <= 0 {
		return "", fmt.Errorf("[terminal:EncodeGraphics] invalid image id %d", imageID)
	}
	if columns <= 0 || rows <= 0 {
		return "", fmt.Errorf("[terminal:EncodeGraphics] invalid placement %dx%d", columns, rows)
	}

	bounds := source.Bounds()
	if bounds.Empty() {
		return "", fmt.Errorf("[terminal:EncodeGraphics] empty source image")
	}

	var buffer bytes.Buffer
	err := kitty.EncodeGraphics(&buffer, source, &kitty.Options{
		ID:               imageID,
		Action:           kitty.TransmitAndPut,
		Transmission:     kitty.Direct,
		Format:           kitty.RGBA,
		ImageWidth:       bounds.Dx(),
		ImageHeight:      bounds.Dy(),
		Columns:          columns,
		Rows:             rows,
		VirtualPlacement: true,
		DoNotMoveCursor:  true,
		Quiet:            2,
		Chunk:            true,
	})
	if err != nil {
		return "", fmt.Errorf("[terminal:EncodeGraphics] encode: %w", err)
	}

	return buffer.String(), nil
}

// DeleteGraphics returns the Kitty delete sequence for the given image ids.
func DeleteGraphics(imageIDs []int) string {
	var builder strings.Builder

	for _, imageID := range imageIDs {
		if imageID <= 0 {
			continue
		}

		options := kitty.Options{
			Action:          kitty.Delete,
			Delete:          kitty.DeleteID,
			DeleteResources: true,
			ID:              imageID,
			Quiet:           2,
		}
		builder.WriteString(ansi.KittyGraphics(nil, options.Options()...))
	}

	return builder.String()
}
