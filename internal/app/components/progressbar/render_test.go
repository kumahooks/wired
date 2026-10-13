package progressbar

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

const testWindowWidth = 80

// newTestModel builds a progress bar with a known loaded track, the shared fixture of the snapshots.
func newTestModel() *Model {
	model := New()
	model.SetProgress(30*time.Second, 4*time.Minute)

	return model
}

func TestRenderIdle(t *testing.T) {
	t.Parallel()

	testutil.AssertSnapshot(t, "render_idle", New().Render(testWindowWidth))
}

func TestRenderPlayingPartial(t *testing.T) {
	t.Parallel()

	testutil.AssertSnapshot(t, "render_playing_partial", newTestModel().Render(testWindowWidth))
}

func TestRenderPlayingFull(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetProgress(4*time.Minute, 4*time.Minute)

	testutil.AssertSnapshot(t, "render_playing_full", model.Render(testWindowWidth))
}

func TestRenderElapsedUnknownTotal(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetProgress(30*time.Second, 0)

	testutil.AssertSnapshot(t, "render_elapsed_unknown_total", model.Render(testWindowWidth))
}

func TestRenderWithHours(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetProgress(time.Hour, 3*time.Hour)

	testutil.AssertSnapshot(t, "render_with_hours", model.Render(testWindowWidth))
}

func TestRenderNarrowTruncated(t *testing.T) {
	t.Parallel()

	testutil.AssertSnapshot(t, "render_narrow_truncated", newTestModel().Render(10))
}

func TestRenderElapsedOverTotal(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetProgress(5*time.Minute, 4*time.Minute)

	testutil.AssertSnapshot(t, "render_elapsed_over_total", model.Render(testWindowWidth))
}

func TestRenderEveryWidthKeepsRequestedWidth(t *testing.T) {
	t.Parallel()

	model := newTestModel()

	for _, width := range []int{40, 60, 80, 120} {
		rendered := testutil.StripANSI(model.Render(width))
		assert.Equal(t, width, lipgloss.Width(rendered), "width=%d render output:\n%s", width, rendered)
	}
}

func TestRenderNarrowWidthTruncatesToWindow(t *testing.T) {
	t.Parallel()

	model := newTestModel()

	for _, width := range []int{1, 10} {
		rendered := testutil.StripANSI(model.Render(width))
		assert.LessOrEqual(t, lipgloss.Width(rendered), width, "width=%d render output:\n%s", width, rendered)
		assert.NotContains(t, rendered, barFillGlyph, "width=%d render output:\n%s", width, rendered)
	}
}

func TestRenderZeroWidthDropsContent(t *testing.T) {
	t.Parallel()

	rendered := testutil.StripANSI(newTestModel().Render(0))

	assert.NotContains(t, rendered, barFillGlyph, "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "00:30", "render output:\n%s", rendered)
}

func TestRenderBarUnknownTotalIsAllEmpty(t *testing.T) {
	t.Parallel()

	rendered := testutil.StripANSI(New().renderBar(20))

	assert.Equal(t, strings.Repeat(barEmptyGlyph, 20), rendered)
}

func TestRenderBarPartialFillPinsHead(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetProgress(30*time.Second, 4*time.Minute)

	rendered := testutil.StripANSI(model.renderBar(20))

	assert.Equal(
		t,
		strings.Repeat(barFillGlyph, 2)+barHeadGlyph+strings.Repeat(barEmptyGlyph, 17),
		rendered,
	)
}

func TestRenderBarElapsedOverTotalClampsToFull(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetProgress(5*time.Minute, 4*time.Minute)

	rendered := testutil.StripANSI(model.renderBar(20))

	assert.Equal(
		t,
		strings.Repeat(barFillGlyph, 20),
		rendered,
		"an elapsed past the total must clamp the bar full, dropping the playhead",
	)
}
