package audio

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kumahooks/wiretag"
	_ "golang.org/x/image/webp"
)

const (
	coverImageFileName     = "cover"       // the optional directory file's base name that holds an album cover.
	frontCoverPictureType  = "Front Cover" // the wiretag picture type preferred over any other embedded picture.
	maxCoverImageBytes     = 16 << 20      // the largest encoded cover read from a file.
	maxCoverImageDimension = 2048          // the largest accepted cover width or height, in pixels.
)

// coverImageExtensionPriority returns the preference rank of a supported directory cover extension.
func coverImageExtensionPriority(extension string) (int, bool) {
	switch strings.ToLower(extension) {
	case ".jpg":
		return 0, true
	case ".jpeg":
		return 1, true
	case ".png":
		return 2, true
	case ".webp":
		return 3, true
	default:
		return 0, false
	}
}

// LoadAlbumCover resolves the image an album renders. It looks for the first decodable embedded picture across the
// album's tracks, preferring a Front Cover picture.
//
// When no track has a usable picture, it checks the first track's directory for a supported cover file.
func LoadAlbumCover(ctx context.Context, trackPaths []string) (image.Image, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("[audio:LoadAlbumCover] context: %w", err)
	}
	if len(trackPaths) == 0 {
		return nil, nil
	}

	embeddedImage, embeddedErr := loadEmbeddedCover(ctx, trackPaths)
	if embeddedImage != nil {
		return embeddedImage, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("[audio:LoadAlbumCover] context: %w", err)
	}

	directoryImage, directoryErr := loadDirectoryCover(ctx, filepath.Dir(trackPaths[0]))
	if directoryImage != nil {
		return directoryImage, nil
	}
	if directoryErr != nil {
		return nil, directoryErr
	}
	if embeddedErr != nil {
		return nil, embeddedErr
	}

	return nil, nil
}

// loadEmbeddedCover returns either the first front cover found across the tracks, or the first decodable picture.
func loadEmbeddedCover(ctx context.Context, trackPaths []string) (image.Image, error) {
	var fallback image.Image
	readableFiles := 0

	for _, trackPath := range trackPaths {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("[audio:loadEmbeddedCover] context: %w", err)
		}

		frontCover, otherPicture, isReadable, err := embeddedCoverFromFile(ctx, trackPath, fallback == nil)
		if err != nil {
			return nil, err
		}
		if !isReadable {
			continue
		}

		readableFiles++
		if frontCover != nil {
			return frontCover, nil
		}
		if fallback == nil && otherPicture != nil {
			fallback = otherPicture
		}
	}

	if readableFiles == 0 {
		return nil, fmt.Errorf("[audio:loadEmbeddedCover] no readable track files")
	}

	return fallback, nil
}

// embeddedCoverFromFile reads the file's PICTURE complex properties and returns its front cover and, when requested,
// its first other decodable picture. Non-front pictures are not decoded when needFallback is false.
func embeddedCoverFromFile(
	ctx context.Context,
	trackPath string,
	needFallback bool,
) (image.Image, image.Image, bool, error) {
	file, err := wiretag.Open(trackPath)
	if err != nil {
		return nil, nil, false, nil
	}
	defer file.Close()

	// TODO: there's a design problem within wiretag where we can only bound cap the size on decoding, not allocation.
	properties, err := file.ComplexPropertyValues("PICTURE")
	if err != nil {
		return nil, nil, true, nil
	}

	var fallback image.Image
	for _, property := range properties {
		if err := ctx.Err(); err != nil {
			return nil, nil, true, fmt.Errorf("[audio:embeddedCoverFromFile] context: %w", err)
		}

		pictureType, _ := property["pictureType"].(string)
		isFrontCover := pictureType == frontCoverPictureType
		if !isFrontCover && !needFallback {
			continue
		}

		rawData, ok := property["data"].([]byte)
		if !ok || len(rawData) == 0 || len(rawData) > maxCoverImageBytes {
			continue
		}

		decoded := decodeCoverImage(rawData)
		if decoded == nil {
			continue
		}

		if isFrontCover {
			return decoded, nil, true, nil
		}
		if fallback == nil {
			fallback = decoded
		}
	}

	return nil, fallback, true, nil
}

// directoryCoverCandidate is one cover file found beside the album's first track.
type directoryCoverCandidate struct {
	path     string // the candidate's full path.
	name     string // the candidate's file name.
	priority int    // the extension's preference rank.
}

// loadDirectoryCover returns the first decodable cover file in the directory, ordered by extension preference.
func loadDirectoryCover(ctx context.Context, directory string) (image.Image, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("[audio:loadDirectoryCover] read directory %s: %w", directory, err)
	}

	candidates := make([]directoryCoverCandidate, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		extension := filepath.Ext(name)
		priority, supported := coverImageExtensionPriority(extension)
		if !supported || !strings.EqualFold(strings.TrimSuffix(name, extension), coverImageFileName) {
			continue
		}

		candidates = append(candidates, directoryCoverCandidate{
			path:     filepath.Join(directory, name),
			name:     name,
			priority: priority,
		})
	}

	slices.SortFunc(candidates, func(left directoryCoverCandidate, right directoryCoverCandidate) int {
		return cmp.Or(
			cmp.Compare(left.priority, right.priority),
			strings.Compare(left.name, right.name),
		)
	})

	var firstReadErr error
	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("[audio:loadDirectoryCover] context: %w", err)
		}

		coverData, err := readCoverFile(candidate.path)
		if err != nil {
			if firstReadErr == nil {
				firstReadErr = err
			}
			continue
		}
		if coverData == nil {
			continue
		}

		if cover := decodeCoverImage(coverData); cover != nil {
			return cover, nil
		}
	}

	if firstReadErr != nil {
		return nil, firstReadErr
	}

	return nil, nil
}

// readCoverFile reads a cover file, rejecting files and payloads that exceed the encoded cover cap before allocating.
func readCoverFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("[audio:readCoverFile] stat %s: %w", path, err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxCoverImageBytes {
		return nil, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("[audio:readCoverFile] open %s: %w", path, err)
	}
	defer file.Close()

	info, err = file.Stat()
	if err != nil {
		return nil, fmt.Errorf("[audio:readCoverFile] stat open file %s: %w", path, err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxCoverImageBytes {
		return nil, nil
	}

	coverData, err := io.ReadAll(io.LimitReader(file, maxCoverImageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("[audio:readCoverFile] read %s: %w", path, err)
	}
	if len(coverData) > maxCoverImageBytes {
		return nil, nil
	}

	return coverData, nil
}

// decodeCoverImage decodes an encoded cover after checking its payload size and dimensions.
func decodeCoverImage(coverData []byte) image.Image {
	if len(coverData) == 0 || len(coverData) > maxCoverImageBytes {
		return nil
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(coverData))
	if err != nil {
		return nil
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil
	}
	if config.Width > maxCoverImageDimension || config.Height > maxCoverImageDimension {
		return nil
	}

	decoded, _, err := image.Decode(bytes.NewReader(coverData))
	if err != nil {
		return nil
	}

	return decoded
}
