package initializing

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/logging"
	"wired/internal/core/testutil"
)

var logTimestampPattern = regexp.MustCompile(`\(\d{2}/\d{2} \d{2}:\d{2}:\d{2}\.\d{3}\)`)

func renderForSnapshot(model *Model, windowWidth int, windowHeight int) string {
	return logTimestampPattern.ReplaceAllString(model.Render(windowWidth, windowHeight), "(TIMESTAMP)")
}

func TestRenderDefaultModel(t *testing.T) {
	t.Parallel()

	model, _ := newTestModel(t)
	model.SetConfigError()

	testutil.AssertSnapshot(t, "render_default", renderForSnapshot(model, 80, 24))
}

func TestRenderWithNormalAndErrorLogs(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	logger.Append(logging.LevelInfo, "config loaded successfully")
	logger.Append(logging.LevelWarning, "theme.surface must be a hex color")
	logger.Append(logging.LevelInfo, "library discovery starting")
	model.SetConfigError()

	testutil.AssertSnapshot(t, "render_logs_normal_and_error", renderForSnapshot(model, 80, 24))
}

func TestRenderAllErrorLogs(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	logger.Append(logging.LevelWarning, "config parse failed")
	logger.Append(logging.LevelWarning, "keybinds.select must have at least one binding")
	logger.Append(logging.LevelWarning, "theme.track must be a #RRGGBB hex color")
	model.SetConfigError()

	testutil.AssertSnapshot(t, "render_all_errors", renderForSnapshot(model, 80, 24))
}

func TestRenderTooSmallWindow(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	logger.Append(logging.LevelInfo, "config loaded successfully")

	rendered := testutil.StripANSI(model.Render(minWindowWidth-1, 24))
	assert.Contains(t, rendered, smallWindowText, "render output:\n%s", rendered)

	testutil.AssertSnapshot(t, "render_too_small", renderForSnapshot(model, 40, 10))
}

func TestRenderContainsCardHeader(t *testing.T) {
	t.Parallel()

	model, _ := newTestModel(t)

	rendered := testutil.StripANSI(model.Render(80, 24))
	assert.True(
		t,
		strings.Contains(rendered, "wire(d) is starting..."),
		"render output missing card header substring:\n%s",
		rendered,
	)
}

func TestFormatLog(t *testing.T) {
	t.Parallel()

	log := logging.Log{
		Timestamp: time.Date(2026, time.December, 22, 15, 4, 5, 123_000_000, time.UTC),
		Level:     logging.LevelInfo,
		Message:   "config loaded successfully",
	}

	assert.Equal(t, "(22/12 15:04:05.123) [INFO] - config loaded successfully", formatLog(log))
}

func TestFormatLogFlattensLineBreaks(t *testing.T) {
	t.Parallel()

	log := logging.Log{
		Timestamp: time.Date(2026, time.December, 22, 15, 4, 5, 123_000_000, time.UTC),
		Level:     logging.LevelInfo,
		Message:   "first\r\nsecond\nthird\rfourth",
	}

	assert.Equal(t, "(22/12 15:04:05.123) [INFO] - first second third fourth", formatLog(log))
}

func TestRenderLogTruncatesToLogAreaWidth(t *testing.T) {
	t.Parallel()

	model, _ := newTestModel(t)
	log := logging.Log{
		Timestamp: time.Date(2026, time.December, 22, 15, 4, 5, 123_000_000, time.UTC),
		Level:     logging.LevelInfo,
		Message:   strings.Repeat("x", logAreaContentWidth*2),
	}

	rendered := testutil.StripANSI(model.renderLog(log))
	assert.Equal(t, logAreaContentWidth, ansi.StringWidth(rendered))
	assert.True(t, strings.HasSuffix(rendered, "…"))
	assert.NotContains(t, rendered, "\n")
}

func TestRenderLogAreaKeepsFixedHeight(t *testing.T) {
	t.Parallel()

	emptyModel, _ := newTestModel(t)
	assert.Equal(t, maxVisibleLogLines, lipgloss.Height(emptyModel.renderLogArea()))

	model, logger := newTestModel(t)
	for index := range maxVisibleLogLines {
		logger.Append(
			logging.LevelInfo,
			fmt.Sprintf("entry-%d %s", index, strings.Repeat("x", logAreaContentWidth*2)),
		)
	}

	area := model.renderLogArea()
	assert.Equal(t, maxVisibleLogLines, lipgloss.Height(area))

	rendered := testutil.StripANSI(area)
	for index := range maxVisibleLogLines {
		assert.Contains(t, rendered, fmt.Sprintf("entry-%d", index))
	}
}
