package audio

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kumahooks/wiretag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFileMetatagsReadsProperties(t *testing.T) {
	t.Parallel()

	metatags, err := LoadFileMetatags(context.Background(), filepath.Join("testdata", "complete_boa_fool.flac"))
	require.NoError(t, err)
	require.NotEmpty(t, metatags)

	assert.Equal(t, []string{"Fool"}, metatags["TITLE"])
	assert.Equal(t, []string{"bôa"}, metatags["ARTIST"])
	assert.NotEmpty(t, metatags["ALBUM"])
}

func TestLoadFileMetatagsMissingFileErrors(t *testing.T) {
	t.Parallel()

	missingPath := filepath.Join(t.TempDir(), "missing.flac")

	_, err := LoadFileMetatags(context.Background(), missingPath)
	require.Error(t, err)
	assert.True(
		t,
		errors.Is(err, wiretag.ErrOpen) || errors.Is(err, wiretag.ErrInvalid),
		"err = %v, want a wiretag open error",
		err,
	)
}

func TestLoadFileMetatagsCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := LoadFileMetatags(ctx, filepath.Join("testdata", "complete_boa_fool.flac"))
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestLoadFileMetatagsReadsMultipleValues(t *testing.T) {
	t.Parallel()

	testData, err := os.ReadFile(filepath.Join("testdata", "complete_boa_fool.flac"))
	require.NoError(t, err)

	trackPath := filepath.Join(t.TempDir(), "multi-genre.flac")
	require.NoError(t, os.WriteFile(trackPath, testData, 0o644))

	file, err := wiretag.Open(trackPath)
	require.NoError(t, err)
	defer file.Close()

	require.NoError(t, file.AppendProperty("GENRE", "ambient"))
	require.NoError(t, file.AppendProperty("GENRE", "techno"))
	require.NoError(t, file.Save())

	file.Close()

	metatags, err := LoadFileMetatags(context.Background(), trackPath)
	require.NoError(t, err)

	genres := metatags["GENRE"]
	assert.Contains(t, genres, "ambient")
	assert.Contains(t, genres, "techno")
	assert.GreaterOrEqual(t, len(genres), 3, "every genre value must be read")
}
