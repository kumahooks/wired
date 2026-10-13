package audio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/vorbis"
	"github.com/gopxl/beep/v2/wav"
)

// ErrUnsupportedFormat says the file extension has no decoder, so the track cannot be played.
var ErrUnsupportedFormat = errors.New("format not supported for playback")

// decodeFunc turns an open file into a decoder, plus the format it decoded as.
type decodeFunc func(io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error)

// decodeFromReader erases the reader-only signature difference of flac and wav.
func decodeFromReader(decode func(io.Reader) (beep.StreamSeekCloser, beep.Format, error)) decodeFunc {
	return func(file io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
		return decode(file)
	}
}

// supportedDecoders maps a track's file extension to its beep decoder.
var supportedDecoders = map[string]decodeFunc{
	".mp3":  mp3.Decode,
	".flac": decodeFromReader(flac.Decode),
	".wav":  decodeFromReader(wav.Decode),
	".ogg":  vorbis.Decode,
}

// IsTrackFormatSupported reports whether the track at filePath has a decoder, judged by its file extension.
func IsTrackFormatSupported(filePath string) bool {
	fileExtension := strings.ToLower(filepath.Ext(filePath))
	_, isSupported := supportedDecoders[fileExtension]

	return isSupported
}

// openDecoder decodes the track at filePath, picking the decoder by file extension.
func openDecoder(filePath string) (beep.StreamSeekCloser, beep.Format, error) {
	fileExtension := strings.ToLower(filepath.Ext(filePath))
	formatName := strings.TrimPrefix(fileExtension, ".")
	if formatName == "" {
		formatName = "unknown"
	}

	decode, isSupported := supportedDecoders[fileExtension]
	if !isSupported {
		return nil, beep.Format{}, fmt.Errorf("[audio:openDecoder] %s: %w", formatName, ErrUnsupportedFormat)
	}

	file, fileErr := openTrackFile(filePath)
	if fileErr != nil {
		return nil, beep.Format{}, fileErr
	}

	decoder, format, decodeErr := decode(file)
	if decodeErr != nil {
		_ = file.Close()

		return nil, beep.Format{}, fmt.Errorf("[audio:openDecoder] decode %s file: %w", formatName, decodeErr)
	}

	return decoder, format, nil
}

// openTrackFile opens the track file for reading.
func openTrackFile(filePath string) (io.ReadCloser, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("[audio:openTrackFile] open file: %w", err)
	}

	return file, nil
}
