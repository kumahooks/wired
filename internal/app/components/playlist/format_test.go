package playlist

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/audio"
	"wired/internal/core/testutil"
)

func TestFormatTrackLength(t *testing.T) {
	t.Parallel()

	assert.Equal(t, missingTagValue, formatTrackLength(0), "a zero length must render the missing tag placeholder")
	assert.Equal(t, "0:05", formatTrackLength(5))
	assert.Equal(t, "3:42", formatTrackLength(222))
	assert.Equal(t, "1:00:00", formatTrackLength(3600))
	assert.Equal(t, "1:02:03", formatTrackLength(3723))
}

func TestFormatTrackExtension(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "flac", formatTrackExtension("/music/track01.flac"))
	assert.Equal(t, "mp3", formatTrackExtension("/music/song.mp3"))
	assert.Equal(
		t,
		missingTagValue,
		formatTrackExtension("/music/noextension"),
		"an extensionless path must render the placeholder",
	)
}

func TestFormatStringValue(t *testing.T) {
	t.Parallel()

	assert.Equal(t, missingTagValue, formatStringValue(""), "an empty string must render the missing tag placeholder")
	assert.Equal(t, "Amber", formatStringValue("Amber"))
	assert.Equal(t, "Autechre", formatStringValue("Autechre"))
}

func TestFormatTrackSampleRate(t *testing.T) {
	t.Parallel()

	assert.Equal(
		t,
		missingTagValue,
		formatTrackSampleRate(0),
		"a zero sample rate must render the missing tag placeholder",
	)
	assert.Equal(t, "44.1kHz", formatTrackSampleRate(44100))
	assert.Equal(t, "48.0kHz", formatTrackSampleRate(48000))
}

func TestFormatTrackBitrate(t *testing.T) {
	t.Parallel()

	assert.Equal(t, missingTagValue, formatTrackBitrate(0), "a zero bitrate must render the missing tag placeholder")
	assert.Equal(t, "320kbps", formatTrackBitrate(320))
}

func TestTrackCellsSizeUsesReadableByteSize(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "0 B", trackCells(&audio.AudioFile{}, "0")[8])
	assert.Equal(t, "7.9 MiB", trackCells(&audio.AudioFile{SizeBytes: 8_300_000}, "0")[8])
}

func TestTrackCellsOrder(t *testing.T) {
	t.Parallel()

	track := audio.AudioFile{
		Path:       "/music/track01.flac",
		Title:      "song",
		Artist:     "Autechre",
		Album:      "Amber",
		Length:     222,
		Bitrate:    320,
		Samplerate: 44100,
		SizeBytes:  8_300_000,
	}

	assert.Equal(
		t,
		[]string{"7", "song", "Amber", "Autechre", "3:42", "flac", "44.1kHz", "320kbps", "7.9 MiB"},
		trackCells(&track, "7"),
		"trackCells must render the cells in the queue card's column order",
	)
}

func TestTrackCellsTrackTitleFallbackUsesPath(t *testing.T) {
	t.Parallel()

	track := audio.AudioFile{Path: "/music/untitled.flac"}

	cells := trackCells(&track, "1")

	assert.Equal(t, "/music/untitled.flac", cells[1], "an empty title must fall back to the path in the title cell")
}

func TestBuildRowsIndexAndPlayingGlyph(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")

	rows := model.buildRows()

	require.Len(t, rows, 3)
	assert.Equal(t, "0", rows[0].Columns[0])
	assert.Equal(
		t,
		playingTrackGlyph,
		testutil.StripANSI(rows[1].Columns[0]),
		"the playing track's index cell must render the playing glyph",
	)
	assert.Equal(t, "2", rows[2].Columns[0])
	for _, row := range rows {
		assert.NotEmpty(t, row.Key)
		assert.Len(t, row.Columns, len(queueColumnHeaders()), "every row must carry one cell per column")
	}
}

func TestQueueColumnTableLengthsCouple(t *testing.T) {
	t.Parallel()

	require.Len(t, queueColumnWidthPercents(), len(queueColumnHeaders()), "headers and percents must couple per column")
}

func TestGlyphRebuildsOnPlayingTrackChange(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// a user-triggered play rebuilds the card with the glyph on the played row.
	model.SetPlayingTrack("/music/track02.flac")
	rendered := testutil.StripANSI(model.Render(120, 16))
	assert.Contains(
		t,
		rendered,
		playingTrackGlyph,
		"the played track's row must render the glyph after SetPlayingTrack",
	)

	// an auto-advanced track (track end, isNextTrack path) rebuilds too.
	_, hasTrack := model.AdvancePlayingTrack()
	require.True(t, hasTrack)
	rows := model.buildRows()
	assert.Equal(
		t,
		playingTrackGlyph,
		testutil.StripANSI(rows[2].Columns[0]),
		"the advanced track's row must render the glyph after AdvancePlayingTrack",
	)

	// the previously played row drops the glyph back to its queue index.
	assert.Equal(t, "0", model.buildRows()[0].Columns[0], "a track no longer playing must render its queue index again")
}

func TestPlayingRowCarriesVisualStyle(t *testing.T) {
	t.Parallel()

	// the playing track's row carries its own visual style, replacing the card's normal row style.
	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")

	rows := model.buildRows()
	for _, row := range rows {
		if row.Key == "/music/track02.flac" {
			assert.NotNil(t, row.VisualStyle, "the playing track's row must carry its visual style")
		} else {
			assert.Nil(t, row.VisualStyle, "a non-playing row must carry no visual style")
		}
	}
}

func TestPlayingRowRenderCarriesAccentForeground(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")

	rendered := model.Render(120, 16)

	assert.Contains(
		t,
		rendered,
		"\x1b[1;38;2;173;112;132m▶",
		"the playing row must render the accent foreground, render output:\n%s", rendered,
	)
	assert.NotContains(
		t,
		rendered,
		"\x1b[1;38;2;173;112;132mtitle of /music/track01",
		"a non-playing row's title must not carry the accent foreground, render output:\n%s",
		rendered,
	)
}

func TestCursorOnPlayingRowWinsHighlight(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")
	model.playlistCard.cursor = 1
	model.playlistCard.cursorKey = "/music/track02.flac"
	model.rebuildCard()

	rendered := model.Render(120, 16)
	lines := strings.Split(rendered, "\n")
	for _, line := range lines {
		if strings.Contains(line, "\u25b6") {
			assert.Contains(
				t,
				line,
				"48;2;184;116;138",
				"the cursor on the playing row must render the inverted highlight, line=%q", line,
			)
			assert.Contains(
				t,
				line,
				"\x1b[1;",
				"the cursor on the playing row must render the focused foreground, line=%q", line,
			)
		}
	}
}
