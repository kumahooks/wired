package audio

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/kumahooks/wiretag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// encodeTestPNG returns a PNG of the given size filled with fill.
func encodeTestPNG(t *testing.T, width int, height int, fill color.Color) []byte {
	t.Helper()

	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, fill)
		}
	}

	var buffer bytes.Buffer
	require.NoError(t, png.Encode(&buffer, picture))

	return buffer.Bytes()
}

// encodeTestJPEG returns a JPEG of the given size filled with fill.
func encodeTestJPEG(t *testing.T, width int, height int, fill color.Color) []byte {
	t.Helper()

	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, fill)
		}
	}

	var buffer bytes.Buffer
	require.NoError(t, jpeg.Encode(&buffer, picture, &jpeg.Options{Quality: 90}))

	return buffer.Bytes()
}

// paddedTestPNG returns a valid PNG followed by zero padding past the encoded cover cap.
func paddedTestPNG(t *testing.T) []byte {
	t.Helper()

	validPNG := encodeTestPNG(t, 4, 4, color.White)
	padded := make([]byte, maxCoverImageBytes+1)
	copy(padded, validPNG)

	return padded
}

// writeTestFile writes data under root/name and returns its full path.
func writeTestFile(t *testing.T, root string, name string, data []byte) string {
	t.Helper()

	path := filepath.Join(root, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, data, 0o644))

	return path
}

// copyTestFile copies source into destination.
func copyTestFile(t *testing.T, source string, destination string) {
	t.Helper()

	data, err := os.ReadFile(source)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(destination, data, 0o644))
}

// embedTestPicture stores picture in the audio file at path.
func embedTestPicture(t *testing.T, path string, picture wiretag.Picture) {
	t.Helper()

	file, err := wiretag.Open(path)
	require.NoError(t, err)
	defer file.Close()

	require.NoError(t, file.SetComplexProperty("PICTURE", picture.ComplexProperty()))
	require.NoError(t, file.Save())
}

// appendTestPicture appends picture to the audio file at path.
func appendTestPicture(t *testing.T, path string, picture wiretag.Picture) {
	t.Helper()

	file, err := wiretag.Open(path)
	require.NoError(t, err)
	defer file.Close()

	require.NoError(t, file.AppendComplexProperty("PICTURE", picture.ComplexProperty()))
	require.NoError(t, file.Save())
}

func TestLoadAlbumCoverNoArt(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	trackPath := filepath.Join(root, "track.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), trackPath)

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	assert.Nil(t, cover)

	cover, err = LoadAlbumCover(context.Background(), nil)
	require.NoError(t, err)
	assert.Nil(t, cover)
}

func TestLoadAlbumCoverDirectoryFallback(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	coverData := encodeTestPNG(t, 4, 3, color.RGBA{R: 0xff, A: 0xff})
	writeTestFile(t, root, "cover.png", coverData)
	trackPath := writeTestFile(t, root, "track.flac", []byte("not audio"))

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	require.NotNil(t, cover)
	assert.Equal(t, 4, cover.Bounds().Dx())
	assert.Equal(t, 3, cover.Bounds().Dy())
}

func TestLoadAlbumCoverDirectoryUsesFirstTrackDirectory(t *testing.T) {
	t.Parallel()

	firstDirectory := t.TempDir()
	secondDirectory := t.TempDir()
	writeTestFile(t, firstDirectory, "cover.png", encodeTestPNG(t, 2, 2, color.White))
	writeTestFile(t, secondDirectory, "cover.png", encodeTestPNG(t, 5, 5, color.Black))

	firstTrack := writeTestFile(t, firstDirectory, "01.flac", []byte("not audio"))
	secondTrack := writeTestFile(t, secondDirectory, "02.flac", []byte("not audio"))

	cover, err := LoadAlbumCover(context.Background(), []string{firstTrack, secondTrack})
	require.NoError(t, err)
	require.NotNil(t, cover)
	assert.Equal(t, 2, cover.Bounds().Dx())

	// the second directory alone is never inspected because the first track does not live there.
	emptyFirstDirectory := t.TempDir()
	emptyTrack := filepath.Join(emptyFirstDirectory, "01.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), emptyTrack)

	emptyCover, err := LoadAlbumCover(context.Background(), []string{emptyTrack, secondTrack})
	require.NoError(t, err)
	assert.Nil(t, emptyCover)
}

func TestLoadAlbumCoverDirectoryFormatPriority(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	trackPath := writeTestFile(t, root, "track.flac", []byte("not audio"))
	writeTestFile(t, root, "cover.png", encodeTestPNG(t, 7, 7, color.White))
	writeTestFile(t, root, "Cover.JPG", encodeTestJPEG(t, 3, 3, color.Black))

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	require.NotNil(t, cover)
	assert.Equal(t, 3, cover.Bounds().Dx(), "jpg wins over png regardless of the file name case")
}

func TestLoadAlbumCoverRejectsOversizeDirectoryCover(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	trackPath := filepath.Join(root, "track.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), trackPath)
	writeTestFile(t, root, "cover.png", paddedTestPNG(t))

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	assert.Nil(t, cover)
}

func TestLoadAlbumCoverPrefersEmbeddedFrontCover(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	trackPath := filepath.Join(root, "track.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), trackPath)
	writeTestFile(t, root, "cover.png", encodeTestPNG(t, 9, 9, color.White))

	embedTestPicture(t, trackPath, wiretag.Picture{
		MIMEType:    "image/png",
		PictureType: frontCoverPictureType,
		Data:        encodeTestPNG(t, 4, 4, color.Black),
	})

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	require.NotNil(t, cover)
	assert.Equal(t, 4, cover.Bounds().Dx(), "the embedded picture wins over the directory cover")
}

func TestLoadAlbumCoverPrefersFrontCoverAcrossTracks(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	firstTrack := filepath.Join(root, "01.flac")
	secondTrack := filepath.Join(root, "02.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), firstTrack)
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), secondTrack)

	embedTestPicture(t, firstTrack, wiretag.Picture{
		MIMEType:    "image/png",
		PictureType: "Back Cover",
		Data:        encodeTestPNG(t, 3, 3, color.Black),
	})
	embedTestPicture(t, secondTrack, wiretag.Picture{
		MIMEType:    "image/png",
		PictureType: frontCoverPictureType,
		Data:        encodeTestPNG(t, 5, 5, color.White),
	})

	cover, err := LoadAlbumCover(context.Background(), []string{firstTrack, secondTrack})
	require.NoError(t, err)
	require.NotNil(t, cover)
	assert.Equal(t, 5, cover.Bounds().Dx())
}

func TestLoadAlbumCoverFallsBackWhenEmbeddedPictureIsUndecodable(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	trackPath := filepath.Join(root, "track.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), trackPath)
	writeTestFile(t, root, "cover.png", encodeTestPNG(t, 6, 6, color.White))

	embedTestPicture(t, trackPath, wiretag.Picture{
		MIMEType:    "image/png",
		PictureType: frontCoverPictureType,
		Data:        []byte("not an image"),
	})

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	require.NotNil(t, cover)
	assert.Equal(t, 6, cover.Bounds().Dx())
}

func TestLoadAlbumCoverPrefersFrontCoverWithinFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	trackPath := filepath.Join(root, "track.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), trackPath)

	appendTestPicture(t, trackPath, wiretag.Picture{
		MIMEType:    "image/png",
		PictureType: "Back Cover",
		Data:        encodeTestPNG(t, 3, 3, color.Black),
	})
	appendTestPicture(t, trackPath, wiretag.Picture{
		MIMEType:    "image/png",
		PictureType: frontCoverPictureType,
		Data:        encodeTestPNG(t, 5, 5, color.White),
	})

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	require.NotNil(t, cover)
	assert.Equal(t, 5, cover.Bounds().Dx(), "the front cover wins over an earlier back cover in the same file")
}

func TestLoadAlbumCoverValidAudioWithoutPicture(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	trackPath := filepath.Join(root, "track.flac")
	copyTestFile(t, filepath.Join("testdata", "complete_boa_fool.flac"), trackPath)

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.NoError(t, err)
	assert.Nil(t, cover)
}

func TestLoadAlbumCoverContextCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cover, err := LoadAlbumCover(ctx, []string{"/music/01.flac"})
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, cover)
}

func TestLoadAlbumCoverPropagatesDirectoryReadError(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	blockerPath := writeTestFile(t, root, "blocker", []byte("not a directory"))
	trackPath := filepath.Join(blockerPath, "track.flac")

	cover, err := LoadAlbumCover(context.Background(), []string{trackPath})
	require.Error(t, err)
	assert.Nil(t, cover)
}

func TestDecodeCoverImageRejectsOversizedPayload(t *testing.T) {
	t.Parallel()

	assert.Nil(t, decodeCoverImage(paddedTestPNG(t)))
}

func TestReadCoverFileRejectsOversizedPayload(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "cover.png")
	require.NoError(t, os.WriteFile(path, paddedTestPNG(t), 0o644))

	coverData, err := readCoverFile(path)
	require.NoError(t, err)
	assert.Nil(t, coverData)
}

func TestDecodeCoverImageRejectsDimensionCap(t *testing.T) {
	t.Parallel()

	assert.Nil(t, decodeCoverImage(encodeTestPNG(t, maxCoverImageDimension+1, 1, color.White)))
}

func TestReadCoverFileRejectsNonRegularFile(t *testing.T) {
	t.Parallel()

	directoryPath := filepath.Join(t.TempDir(), "cover.png")
	require.NoError(t, os.Mkdir(directoryPath, 0o755))

	coverData, err := readCoverFile(directoryPath)
	require.NoError(t, err)
	assert.Nil(t, coverData)
}
