package footer

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

const testWindowWidth = 80

// newTestModel builds an idle footer at full volume with the app name set, the shared fixture of the snapshots.
func newTestModel() *Model {
	model := New()
	model.SetAppName("wire_d")
	model.SetVolume(100)

	return model
}

func TestRenderPlayingFull(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("song title")

	testutil.AssertSnapshot(t, "render_playing_full", model.Render(testWindowWidth))
}

func TestRenderPlayingLow(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("song title")
	model.SetVolume(30)

	testutil.AssertSnapshot(t, "render_playing_low", model.Render(testWindowWidth))
}

func TestRenderPlayingMuted(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("song title")
	model.SetVolume(0)

	testutil.AssertSnapshot(t, "render_playing_muted", model.Render(testWindowWidth))
}

func TestRenderPausedFull(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePaused)
	model.SetTrackTitle("song title")

	testutil.AssertSnapshot(t, "render_paused_full", model.Render(testWindowWidth))
}

func TestRenderIdleFull(t *testing.T) {
	t.Parallel()

	model := newTestModel()

	testutil.AssertSnapshot(t, "render_idle_full", model.Render(testWindowWidth))
}

func TestRenderIdleFullASCII(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetNerdFont(false)

	testutil.AssertSnapshot(t, "render_idle_full_ascii", model.Render(testWindowWidth))
}

func TestRenderIdleLow(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetVolume(30)

	testutil.AssertSnapshot(t, "render_idle_low", model.Render(testWindowWidth))
}

func TestRenderIdleMuted(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetVolume(0)

	testutil.AssertSnapshot(t, "render_idle_muted", model.Render(testWindowWidth))
}

func TestRenderNoTitleNoApp(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetVolume(100)

	testutil.AssertSnapshot(t, "render_no_title_no_app", model.Render(testWindowWidth))
}

func TestRenderLongTitleTruncated(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("a very long track title that certainly does not fit the bar at all")

	testutil.AssertSnapshot(t, "render_long_title_truncated", model.Render(testWindowWidth))
}

func TestRenderOmitsLeftSeparatorWithoutTitle(t *testing.T) {
	t.Parallel()

	model := newTestModel()

	assert.Equal(t, "", model.renderLeftSeparator(), "an empty title must render no left separator")

	model.SetTrackTitle("a track")

	assert.NotEqual(t, "", model.renderLeftSeparator(), "a set title must render the left separator")
}

func TestRenderOmitsRightSeparatorWithoutAppName(t *testing.T) {
	t.Parallel()

	model := New()

	assert.Equal(t, "", model.renderRightSeparator(), "an empty app name must render no right separator")

	model.SetAppName("wire_d")

	assert.NotEqual(t, "", model.renderRightSeparator(), "a set app name must render the right separator")
}

func TestRenderLongTitlePinsCorners(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("a very long track title that certainly does not fit the bar at all")

	rendered := testutil.StripANSI(model.Render(testWindowWidth))

	assert.True(t, strings.HasPrefix(rendered, "   Playing "), "render output:\n%s", rendered)
	assert.Contains(t, rendered, "100%", "render output:\n%s", rendered)
	assert.True(t, strings.HasSuffix(rendered, "wire_d   "), "render output:\n%s", rendered)
	assert.Equal(t, testWindowWidth, lipgloss.Width(rendered), "render output:\n%s", rendered)
}

func TestRenderEveryWidthKeepsRequestedWidth(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("song title")

	for _, width := range []int{40, 60, 80, 120} {
		rendered := testutil.StripANSI(model.Render(width))
		assert.Equal(t, width, lipgloss.Width(rendered), "width=%d render output:\n%s", width, rendered)
		assert.Contains(t, rendered, "100%", "width=%d render output:\n%s", width, rendered)
		assert.Contains(t, rendered, "wire_d", "width=%d render output:\n%s", width, rendered)
	}
}

func TestRenderNarrowWidthTruncatesToWindow(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("song title")

	for _, width := range []int{1, 10, 20} {
		rendered := testutil.StripANSI(model.Render(width))
		assert.LessOrEqual(t, lipgloss.Width(rendered), width, "width=%d render output:\n%s", width, rendered)
		assert.NotContains(t, rendered, "song title", "width=%d render output:\n%s", width, rendered)
	}
}

func TestRenderZeroWidthDropsTitleWithoutCapping(t *testing.T) {
	t.Parallel()

	model := newTestModel()
	model.SetMode(ModePlaying)
	model.SetTrackTitle("song title")

	rendered := testutil.StripANSI(model.Render(0))
	assert.NotContains(t, rendered, "song title", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "100%", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "wire_d", "render output:\n%s", rendered)
}
