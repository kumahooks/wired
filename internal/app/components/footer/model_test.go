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
	assert.True(t, model.nerdFont, "a new model must start with the Nerd Font glyph set")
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

func TestSetVolumeFormatsIconAndPercentage(t *testing.T) {
	t.Parallel()

	model := New()

	model.SetVolume(50)
	assert.Equal(t, fmt.Sprintf("%s  50%%", volumeIconLow), model.volumeText)

	model.SetVolume(100)
	assert.Equal(t, fmt.Sprintf("%s 100%%", volumeIconHigh), model.volumeText)
}

func TestSetNerdFontReformatsCurrentVolume(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetVolume(30)

	model.SetNerdFont(false)
	assert.Equal(t, fmt.Sprintf("%s  30%%", volumeIconLowASCII), model.volumeText)

	model.SetNerdFont(true)
	assert.Equal(t, fmt.Sprintf("%s  30%%", volumeIconLow), model.volumeText)
}

func TestHeightIsOneLine(t *testing.T) {
	t.Parallel()

	assert.Equal(t, height, New().Height())
}
