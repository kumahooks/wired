package musicbrainz

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/testutil"
)

func TestRenderLoading(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	progress := musicbrainzapi.NewLookupProgress(5)
	progress.SetAttempt(2)
	model.Open(testTrackPath, sampleMetatags(), progress)

	testutil.AssertSnapshot(t, "render_loading", model.Render(80, 24))
}

func TestRenderLoadingShowsAttemptProgress(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	progress := musicbrainzapi.NewLookupProgress(5)
	model.Open(testTrackPath, sampleMetatags(), progress)

	rendered := testutil.StripANSI(model.Render(80, 24))
	assert.Contains(t, rendered, loadingText+" (1/10)")

	progress.SetAttempt(4)
	model.syncLookupProgress()

	rendered = testutil.StripANSI(model.Render(80, 24))
	assert.Contains(t, rendered, loadingText+" (4/10)")
}

func TestRenderReview(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	testutil.AssertSnapshot(t, "render_review", model.Render(100, 30))
}

func TestRenderReviewFocusedFieldAndRejectedChange(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	model.moveReviewFocus(1)
	model.toggleDiff(metatagfields.AlbumFieldKey)

	testutil.AssertSnapshot(t, "render_review_focused_field", model.Render(100, 30))
}

func TestRenderReviewNarrowTruncatesValues(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{
		metatagfields.TitleProperty: {"Xtal"},
	}, nil)
	model.OpenReview(musicbrainzapi.TrackMetadata{
		Title:  "Xtal",
		Album:  "Selected Ambient Works 85-92",
		Artist: "Aphex Twin",
	})

	testutil.AssertSnapshot(t, "render_review_narrow", model.Render(54, 30))
}

func TestRenderTinyWindow(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags(), musicbrainzapi.NewLookupProgress(3))

	testutil.AssertSnapshot(t, "render_tiny_window", model.Render(30, 6))
}

func TestRenderTinyWindowContainsFallbackAndOmitsHeader(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	rendered := testutil.StripANSI(model.Render(30, 6))

	assert.Contains(t, rendered, "the window is too small")
	assert.Contains(t, rendered, "MusicBrainz")
	assert.Contains(t, rendered, "view.")
	assert.NotContains(t, rendered, headerTitle)
	assert.NotContains(t, rendered, applyButtonLabel)
}

func TestRenderReviewOmitsCardsWithoutDiffs(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{
		metatagfields.TitleProperty: {"Old Title"},
	}, nil)
	model.OpenReview(musicbrainzapi.TrackMetadata{
		Title: "Xtal",
	})

	rendered := testutil.StripANSI(model.Render(100, 30))

	assert.Contains(t, rendered, trackCardTitle)
	assert.NotContains(t, rendered, releaseCardTitle)
	assert.Contains(t, rendered, "Old Title")
	assert.Contains(t, rendered, "Xtal")
}

func TestRenderReviewShowsMarkersAndButtons(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	rendered := testutil.StripANSI(model.Render(100, 30))

	assert.Contains(t, rendered, diffAcceptedMarker)
	assert.NotContains(t, rendered, diffRejectedMarker)
	assert.Contains(t, rendered, applyButtonLabel)
	assert.Contains(t, rendered, cancelButtonLabel)

	model.toggleDiff(model.diffs[0].field.Key)
	rendered = testutil.StripANSI(model.Render(100, 30))

	assert.Contains(t, rendered, diffRejectedMarker)
}

func TestRenderNaturalWidthClampsToMax(t *testing.T) {
	t.Parallel()

	shortModel := newTestModel(t)
	shortModel.Open(testTrackPath, audio.Metatags{metatagfields.TitleProperty: {"Old"}}, nil)
	shortModel.OpenReview(musicbrainzapi.TrackMetadata{Title: "Xtal"})
	assert.LessOrEqual(t, shortModel.naturalContentWidth(), maxCardWidth)
	assert.GreaterOrEqual(t, shortModel.naturalContentWidth(), baseCardWidth)

	longModel := newTestModel(t)
	longModel.Open(testTrackPath, audio.Metatags{}, nil)
	longModel.OpenReview(musicbrainzapi.TrackMetadata{
		Title: strings.Repeat("long title ", 20),
	})
	assert.Equal(t, maxCardWidth, longModel.naturalContentWidth())
}

func TestRenderDoesNotExceedWindow(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	windows := [][2]int{
		{120, 40},
		{80, 30},
		{60, 24},
		{30, 6},
		{80, 5},
	}

	for _, window := range windows {
		width, height := window[0], window[1]
		rendered := model.Render(width, height)
		renderedWidth, renderedHeight := lipgloss.Size(rendered)

		assert.LessOrEqual(t, renderedWidth, width, "render at %dx%d exceeds width:\n%s", width, height, rendered)
		assert.LessOrEqual(t, renderedHeight, height, "render at %dx%d exceeds height:\n%s", width, height, rendered)
	}
}
