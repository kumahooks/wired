package albumcard

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildTestModel returns an album card holding two albums.
func buildTestModel() *Model {
	model := New()
	model.SetSections([]Section{
		{
			Header:   "lain",
			AlbumKey: "lain",
			Tracks:   []Track{{Title: "one", Path: "/music/lain/01.flac"}},
		},
		{
			Header:   "wired",
			AlbumKey: "wired",
			Tracks:   []Track{{Title: "two", Path: "/music/wired/01.flac"}},
		},
	})

	return model
}

func TestCoverImageRendersPlaceholderCells(t *testing.T) {
	t.Parallel()

	model := buildTestModel()
	model.SetViewport(120, 24)
	model.SetCoverSupport(true)

	rendered := model.Render(120, 24)
	assert.NotContains(t, rendered, string(kitty.Placeholder), "an album waits for its bitmap transmission")

	model.SetCoverImage("lain", 42)
	model.SetCoverImage("wired", 43)

	rendered = model.Render(120, 24)
	assert.Equal(
		t,
		coverRows*coverColumns*2,
		strings.Count(rendered, string(kitty.Placeholder)),
		"each album renders its own cover block",
	)
}

func TestCoverImagesAreResolvedPerAlbum(t *testing.T) {
	t.Parallel()

	model := buildTestModel()
	model.SetCoverImage("lain", 42)
	model.SetCoverImage("wired", 43)

	firstLines := model.coverLines(model.sections[0])
	secondLines := model.coverLines(model.sections[1])

	require.Len(t, firstLines, coverRows)
	require.Len(t, secondLines, coverRows)
	assert.NotEqual(t, firstLines[0], secondLines[0], "each album carries its own image id")
}

func TestClearCoverImageBlanksSection(t *testing.T) {
	t.Parallel()

	model := buildTestModel()
	model.SetViewport(120, 24)
	model.SetCoverSupport(true)
	model.SetCoverImage("lain", 42)

	model.ClearCoverImage("lain")

	assert.Nil(t, model.coverLines(model.sections[0]))
	rendered := model.Render(120, 24)
	assert.NotContains(t, rendered, string(kitty.Placeholder))
}

func TestResetCoverImagesBlanksEverySection(t *testing.T) {
	t.Parallel()

	model := buildTestModel()
	model.SetCoverImage("lain", 42)
	model.SetCoverImage("wired", 43)

	model.ResetCoverImages()

	assert.Nil(t, model.coverLines(model.sections[0]))
	assert.Nil(t, model.coverLines(model.sections[1]))
}

func TestVisibleAlbumKeysFollowsViewport(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetSections([]Section{
		{Header: "lain", AlbumKey: "lain", Tracks: []Track{{Title: "one", Path: "/music/lain/01.flac"}}},
		{Header: "wired", AlbumKey: "wired", Tracks: []Track{{Title: "two", Path: "/music/wired/01.flac"}}},
	})
	model.SetCoverSupport(true)

	// one block is nine lines tall with a header plus the cover height, so a twelve-line viewport sees both.
	model.SetViewport(120, 12+2)
	assert.Equal(t, []string{"lain", "wired"}, model.VisibleAlbumKeys())

	model.SetViewport(120, 10)
	assert.Equal(t, []string{"lain"}, model.VisibleAlbumKeys(), "only the first block fits")
}

func TestVisibleAlbumKeysFollowsScroll(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetSections([]Section{
		{Header: "lain", AlbumKey: "lain", Tracks: []Track{{Title: "one", Path: "/music/lain/01.flac"}}},
		{Header: "wired", AlbumKey: "wired", Tracks: []Track{{Title: "two", Path: "/music/wired/01.flac"}}},
		{Header: "other", AlbumKey: "other", Tracks: []Track{{Title: "three", Path: "/music/other/01.flac"}}},
	})
	model.SetCoverSupport(true)
	model.SetViewport(120, 10)

	model.SeedSelection()
	model.MoveCursor(4)

	visible := model.VisibleAlbumKeys()
	assert.NotContains(t, visible, "lain", "the scrolled-away album is not resolved")
	assert.Contains(t, visible, "other", "the selected album is resolved")
}

func TestVisibleAlbumKeysNeedReservedCoverColumn(t *testing.T) {
	t.Parallel()

	model := buildTestModel()
	model.SetCoverSupport(true)
	model.SetViewport(40, 24)

	assert.Empty(t, model.VisibleAlbumKeys(), "a narrow card does not resolve covers it cannot render")
}

func TestCoverCellSize(t *testing.T) {
	t.Parallel()

	columns, rows := CoverCellSize()
	assert.Equal(t, 12, columns)
	assert.Equal(t, 8, rows)
}
