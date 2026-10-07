package playlist

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

func TestRenderEmptyQueue(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	testutil.AssertSnapshot(t, "render_empty_queue", model.Render(80, 24))
}

func TestRenderPopulatedQueue(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	testutil.AssertSnapshot(t, "render_populated_queue", model.Render(80, 24))
}

func TestRenderPlayingTrack(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")

	testutil.AssertSnapshot(t, "render_playing_track", model.Render(80, 24))
}

func TestRenderQueuedModes(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	pressNamedKey(model, tea.KeyTab, 0)
	model.CycleRepeatMode()

	testutil.AssertSnapshot(t, "render_shuffle_no_repeat", model.Render(80, 24))
}

func TestRenderTinyWindowShowsMessage(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	rendered := testutil.StripANSI(model.Render(20, 6))
	assert.Contains(t, rendered, "small to render", "render output:\n%s", rendered)
	assert.NotContains(
		t,
		rendered,
		"title of /music",
		"the queue rows must not render in a tiny window, render output:\n%s",
		rendered,
	)
}

func TestRenderWideWindowCapsMetadataColumns(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	testutil.AssertSnapshot(t, "render_wide_window", model.Render(160, 24))
}
