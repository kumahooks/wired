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

func copyTestTrack(t *testing.T, trackName string) string {
	t.Helper()

	trackData, err := os.ReadFile(filepath.Join("testdata", trackName))
	require.NoError(t, err)

	trackPath := filepath.Join(t.TempDir(), trackName)
	require.NoError(t, os.WriteFile(trackPath, trackData, 0o644))

	return trackPath
}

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

func TestSaveFileMetatagsWritesChangedProperties(t *testing.T) {
	t.Parallel()

	trackPath := copyTestTrack(t, "complete_boa_fool.flac")

	properties, audioFile, err := SaveFileMetatags(
		context.Background(),
		trackPath,
		map[string][]string{
			"TITLE": {"Edited"},
			"GENRE": {"ambient", "techno"},
		},
	)
	require.NoError(t, err)
	require.NotNil(t, audioFile)

	assert.Equal(t, "Edited", audioFile.Title)
	assert.Equal(t, "bôa", audioFile.Artist)
	assert.Positive(t, audioFile.SizeBytes)
	assert.Equal(t, []string{"Edited"}, properties["TITLE"])
	assert.ElementsMatch(t, []string{"ambient", "techno"}, properties["GENRE"])

	reloadedProperties, err := LoadFileMetatags(context.Background(), trackPath)
	require.NoError(t, err)
	assert.Equal(t, []string{"Edited"}, reloadedProperties["TITLE"])
	assert.ElementsMatch(t, []string{"ambient", "techno"}, reloadedProperties["GENRE"])
}

func TestSaveFileMetatagsOnlyTouchesGivenProperties(t *testing.T) {
	t.Parallel()

	trackPath := copyTestTrack(t, "complete_boa_fool.flac")

	before, err := LoadFileMetatags(context.Background(), trackPath)
	require.NoError(t, err)

	_, _, err = SaveFileMetatags(context.Background(), trackPath, map[string][]string{"GENRE": {"ambient"}})
	require.NoError(t, err)

	after, err := LoadFileMetatags(context.Background(), trackPath)
	require.NoError(t, err)

	assert.Equal(t, before["TITLE"], after["TITLE"])
	assert.Equal(t, before["ARTIST"], after["ARTIST"])
	assert.Equal(t, before["ALBUM"], after["ALBUM"])
	assert.Equal(t, []string{"ambient"}, after["GENRE"])
}

func TestSaveFileMetatagsRemovesEmptyProperties(t *testing.T) {
	t.Parallel()

	trackPath := copyTestTrack(t, "complete_boa_fool.flac")

	_, _, err := SaveFileMetatags(context.Background(), trackPath, map[string][]string{"ALBUM": nil})
	require.NoError(t, err)

	reloadedProperties, err := LoadFileMetatags(context.Background(), trackPath)
	require.NoError(t, err)
	assert.Empty(t, reloadedProperties["ALBUM"])
}

func TestSaveFileMetatagsMissingFileErrors(t *testing.T) {
	t.Parallel()

	missingPath := filepath.Join(t.TempDir(), "missing.flac")

	_, _, err := SaveFileMetatags(context.Background(), missingPath, map[string][]string{"TITLE": {"Edited"}})
	require.Error(t, err)
	assert.True(
		t,
		errors.Is(err, wiretag.ErrOpen) || errors.Is(err, wiretag.ErrInvalid),
		"err = %v, want a wiretag open error",
		err,
	)
}

func TestSaveFileMetatagsCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := SaveFileMetatags(ctx, filepath.Join("testdata", "complete_boa_fool.flac"), nil)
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
