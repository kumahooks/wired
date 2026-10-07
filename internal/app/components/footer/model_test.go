package footer

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

func TestNewSeedsDefaults(t *testing.T) {
	t.Parallel()

	model := New()

	assert.Equal(t, ModeIdle, model.mode)
	assert.Equal(t, "", model.trackText)
	assert.Equal(t, "", model.appNameText)
	assert.Equal(t, fmt.Sprintf("%s 100%%", volumeIconHigh), model.volumeText)
	assert.Equal(t, newStyle(testutil.DefaultTheme()), model.style)
}

func TestApplyThemeRebuildsStyle(t *testing.T) {
	t.Parallel()

	model := New()

	customTheme := testutil.CustomTheme()

	model.ApplyTheme(customTheme)

	assert.Equal(t, newStyle(customTheme), model.style)
}

func TestSetModeSelectsText(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		mode Mode
		want string
	}{
		{ModeIdle, "Idle"},
		{ModePlaying, "Playing"},
		{ModePaused, "Paused"},
	} {
		model := New()
		model.SetMode(test.mode)
		assert.Equal(t, test.want, test.mode.modeText())
	}
}

func TestSetTrackTitleStoresText(t *testing.T) {
	t.Parallel()

	model := New()

	model.SetTrackTitle("a track")
	assert.Equal(t, "a track", model.trackText)
}

func TestSetAppNameStoresText(t *testing.T) {
	t.Parallel()

	model := New()

	model.SetAppName("wire_d")
	assert.Equal(t, "wire_d", model.appNameText)
}

func TestSetVolumeFormatAndIcon(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		percent int
		want    string
	}{
		{0, fmt.Sprintf("%s   0%%", volumeIconMuted)},
		{1, fmt.Sprintf("%s   1%%", volumeIconLow)},
		{50, fmt.Sprintf("%s  50%%", volumeIconLow)},
		{51, fmt.Sprintf("%s  51%%", volumeIconHigh)},
		{100, fmt.Sprintf("%s 100%%", volumeIconHigh)},
	} {
		model := New()
		model.SetVolume(test.percent)
		assert.Equal(t, test.want, model.volumeText, "percent=%d", test.percent)
	}
}

func TestHeightIsOneLine(t *testing.T) {
	t.Parallel()

	assert.Equal(t, height, New().Height())
}
