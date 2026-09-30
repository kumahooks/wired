package audio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gopxl/beep/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenDecoderUnsupportedFormat(t *testing.T) {
	tests := map[string]struct {
		fileName string
	}{
		"m4a is unsupported":          {fileName: "track.m4a"},
		"aac is unsupported":          {fileName: "track.aac"},
		"opus is unsupported":         {fileName: "track.opus"},
		"wma is unsupported":          {fileName: "track.wma"},
		"unknown is unsupported":      {fileName: "track.mkv"},
		"no extension is unsupported": {fileName: "track"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			decoder, format, err := openDecoder(filepath.Join(t.TempDir(), test.fileName))

			assert.Nil(t, decoder)
			assert.Zero(t, format)
			require.Error(t, err)
			assert.ErrorIs(t, err, ErrUnsupportedFormat)
		})
	}
}

func TestOpenDecoderMissingFileIsASystemError(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "gone.mp3")

	decoder, _, err := openDecoder(missingPath)

	assert.Nil(t, decoder)
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrUnsupportedFormat)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestOpenDecoderGarbageFileFailsDecode(t *testing.T) {
	tests := map[string]string{
		"garbage.mp3":  "definitely not mp3",
		"garbage.flac": "definitely not flac",
		"garbage.wav":  "definitely not wav",
		"garbage.ogg":  "definitely not ogg",
	}

	for fileName, garbage := range tests {
		t.Run(fileName, func(t *testing.T) {
			garbagePath := filepath.Join(t.TempDir(), fileName)
			require.NoError(t, os.WriteFile(garbagePath, []byte(garbage), 0o600))

			decoder, _, err := openDecoder(garbagePath)

			assert.Nil(t, decoder)
			require.Error(t, err)
			assert.NotErrorIs(t, err, ErrUnsupportedFormat)
		})
	}
}

func TestOpenDecoderAcceptsSupportedExtensionCaseInsensitively(t *testing.T) {
	garbagePath := filepath.Join(t.TempDir(), "garbage.MP3")
	require.NoError(t, os.WriteFile(garbagePath, []byte("definitely not mp3"), 0o600))

	_, _, err := openDecoder(garbagePath)

	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrUnsupportedFormat)
}

func TestOpenDecoderSucceedsOnTheWavFixture(t *testing.T) {
	decoder, format, err := openDecoder(testTone)
	require.NoError(t, err)
	require.NotNil(t, decoder)
	defer decoder.Close()

	assert.Equal(t, beep.SampleRate(44100), format.SampleRate)
	assert.NoError(t, decoder.Err())
}

func TestOpenDecoderSucceedsOnTheFlacFixture(t *testing.T) {
	decoder, format, err := openDecoder(filepath.Join("testdata", "complete_boa_fool.flac"))
	require.NoError(t, err)
	require.NotNil(t, decoder)
	defer decoder.Close()

	assert.NoError(t, decoder.Err())
	assert.Positive(t, format.SampleRate)
}
