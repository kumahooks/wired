package albumcard

import (
	"bytes"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
	xdraw "golang.org/x/image/draw"

	"wired/internal/core/assets"
)

// coverImageName is the identity the cover placeholder cells and the transmitted bitmap share.
const coverImageName = "placeholder"

var (
	coverImageDecodeOnce sync.Once
	coverImageDecoded    image.Image
)

// decodeCoverImage decodes the embedded placeholder cover once, returning nil when the asset cannot be decoded.
func decodeCoverImage() image.Image {
	// TODO: placeholder is always rendered now. once wiretag can pull the image from an album, each album should render
	// it's own image.
	coverImageDecodeOnce.Do(func() {
		decoded, err := jpeg.Decode(bytes.NewReader(assets.PlaceholderJPEG))
		if err != nil {
			return
		}

		coverImageDecoded = decoded
	})

	return coverImageDecoded
}

// coverImageID returns the stable image id the cover is transmitted under and referenced by its placeholder cells.
func coverImageID() int {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(coverImageName))

	return int(hasher.Sum32())
}

// coverImagePlaceholderCells builds the fixed coverRows x coverColumns grid of Kitty placeholder runes. Each row carries its
// row diacritic, and the foreground color encodes the image id so the terminal maps the cells onto the transmitted bitmap.
func coverImagePlaceholderCells() string {
	imageID := coverImageID()
	placeholderColor := coverPlaceholderColor(imageID)
	colorSequence := ansi.NewStyle().ForegroundColor(placeholderColor).String()
	extraDiacritic := imageID >> 24 & 0xff

	var builder strings.Builder
	for row := range coverRows {
		// the color and the row/column diacritics are written once per row, the terminal fills the columns.
		builder.WriteString(colorSequence)
		builder.WriteRune(kitty.Placeholder)
		builder.WriteRune(kitty.Diacritic(row))
		builder.WriteRune(kitty.Diacritic(0))
		if extraDiacritic > 0 {
			builder.WriteRune(kitty.Diacritic(extraDiacritic))
		}

		for range coverColumns - 1 {
			builder.WriteString(colorSequence)
			builder.WriteRune(kitty.Placeholder)
		}

		if row < coverRows-1 {
			builder.WriteByte('\n')
		}
	}

	return builder.String()
}

// coverPlaceholderColor derives the placeholder cell color that encodes the image id.
func coverPlaceholderColor(imageID int) color.Color {
	if imageID <= 0xff {
		return ansi.IndexedColor(uint8(imageID))
	}

	return color.RGBA{
		R: uint8(imageID >> 16 & 0xff),
		G: uint8(imageID >> 8 & 0xff),
		B: uint8(imageID & 0xff),
		A: 0xff,
	}
}

// coverTransmitMessage encodes the placeholder cover for the Kitty graphics protocol, fitted to the cell box's pixel
// size through the cell pixel dimensions, and returns the raw message that transmits it. It returns false when the
// cover cannot be decoded or encoded.
func coverTransmitMessage(cellPixelWidth int, cellPixelHeight int) (tea.Msg, bool) {
	cover := decodeCoverImage()
	if cover == nil || cellPixelWidth <= 0 || cellPixelHeight <= 0 {
		return nil, false
	}

	fitted := fitCoverImage(cover, coverColumns*cellPixelWidth, coverRows*cellPixelHeight)

	var buffer bytes.Buffer
	err := kitty.EncodeGraphics(&buffer, fitted, &kitty.Options{
		ID:               coverImageID(),
		Action:           kitty.TransmitAndPut,
		Transmission:     kitty.Direct,
		Format:           kitty.RGBA,
		ImageWidth:       fitted.Bounds().Dx(),
		ImageHeight:      fitted.Bounds().Dy(),
		Columns:          coverColumns,
		Rows:             coverRows,
		VirtualPlacement: true,
		DoNotMoveCursor:  true,
		Quiet:            2,
		Chunk:            true,
	})
	if err != nil {
		return nil, false
	}

	return tea.RawMsg{Msg: buffer.String()}, true
}

// fitCoverImage scales the cover to fit within the given pixel bounds.
func fitCoverImage(cover image.Image, maxWidth int, maxHeight int) image.Image {
	bounds := cover.Bounds()
	sourceWidth, sourceHeight := bounds.Dx(), bounds.Dy()
	if sourceWidth == 0 || sourceHeight == 0 {
		return cover
	}

	scale := min(
		float64(maxWidth)/float64(sourceWidth),
		float64(maxHeight)/float64(sourceHeight),
	)
	targetWidth := max(int(float64(sourceWidth)*scale), 1)
	targetHeight := max(int(float64(sourceHeight)*scale), 1)

	scaled := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), cover, bounds, xdraw.Src, nil)

	return scaled
}
