package progressbar

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"wired/internal/core/testutil"
)

func TestNewSeedsDefaults(t *testing.T) {
	t.Parallel()

	model := New()

	assert.Equal(t, time.Duration(0), model.elapsed)
	assert.Equal(t, time.Duration(0), model.total)
	assert.Equal(t, newStyle(testutil.DefaultTheme()), model.style)
}

func TestApplyThemeRebuildsStyle(t *testing.T) {
	t.Parallel()

	model := New()

	customTheme := testutil.CustomTheme()

	model.ApplyTheme(customTheme)

	assert.Equal(t, newStyle(customTheme), model.style)
}

func TestSetProgressStoresElapsedAndTotal(t *testing.T) {
	t.Parallel()

	model := New()

	model.SetProgress(30*time.Second, 4*time.Minute)

	assert.Equal(t, 30*time.Second, model.elapsed)
	assert.Equal(t, 4*time.Minute, model.total)
}

func TestResetDropsProgress(t *testing.T) {
	t.Parallel()

	model := New()
	model.SetProgress(30*time.Second, 4*time.Minute)

	model.Reset()

	assert.Equal(t, time.Duration(0), model.elapsed)
	assert.Equal(t, time.Duration(0), model.total)
}

func TestHeightIsOneLine(t *testing.T) {
	t.Parallel()

	assert.Equal(t, height, New().Height())
}
