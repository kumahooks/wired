package onboarding

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

func TestRenderMinimumWindow(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t))

	rendered := testutil.StripANSI(model.Render(26, 9))
	assert.Contains(t, rendered, buttonLabel, "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "the window is too small", "render output:\n%s", rendered)
}

func TestRenderTinyWindowShowsSizeMessageWidth(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t))

	rendered := testutil.StripANSI(model.Render(25, 20))
	assert.Contains(t, rendered, "the window is too", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, buttonLabel, "render output:\n%s", rendered)
}

func TestRenderTinyWindowShowsSizeMessageHeight(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t))

	rendered := testutil.StripANSI(model.Render(80, 8))
	assert.Contains(t, rendered, "the window is too small", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, buttonLabel, "render output:\n%s", rendered)
}

func TestRenderFitsWindow(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t))

	for _, windowSize := range []struct {
		width  int
		height int
	}{
		{80, 40},  // default window.
		{26, 9},   // minimum fit.
		{25, 9},   // width fallback.
		{80, 8},   // height fallback.
		{120, 60}, // wide window.
	} {
		rendered := model.Render(windowSize.width, windowSize.height)
		assert.True(
			t,
			lipgloss.Height(rendered) <= windowSize.height && lipgloss.Width(rendered) <= windowSize.width,
			"render at %dx%d overflows the window:\n%s",
			windowSize.width,
			windowSize.height,
			testutil.StripANSI(rendered),
		)
	}
}
