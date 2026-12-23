package logs

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"wired/internal/core/logging"
	"wired/internal/core/testutil"
)

var logTimestampPattern = regexp.MustCompile(`\(\d{2}/\d{2} \d{2}:\d{2}:\d{2}\.\d{3}\)`)

const timestampPlaceholder = "(00/00 00:00:00.000)"

func renderForSnapshot(model *Model, windowWidth int, windowHeight int) string {
	return logTimestampPattern.ReplaceAllLiteralString(model.Render(windowWidth, windowHeight), timestampPlaceholder)
}

func TestRenderEmptyLogs(t *testing.T) {
	t.Parallel()

	model, _ := newTestModel(t)
	model.Open()

	testutil.AssertSnapshot(t, "render_empty_logs", renderForSnapshot(model, 80, 24))
}

func TestRenderPopulatedLogs(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	logger.Append(logging.LevelInfo, "", "config loaded successfully")
	logger.Append(logging.LevelWarning, "config:Validate", "theme.surface must be a hex color")
	logger.Append(logging.LevelDebug, "", "library cache loaded")
	model.Open()

	testutil.AssertSnapshot(t, "render_populated_logs", renderForSnapshot(model, 80, 24))
}

func TestRenderTinyWindowShowsMessage(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	logger.Append(logging.LevelInfo, "", "config loaded successfully")
	model.Open()

	rendered := testutil.StripANSI(model.Render(40, 6))
	flattened := strings.Join(strings.Fields(rendered), " ")
	assert.Contains(t, flattened, smallWindowText, "render output:\n%s", rendered)
	assert.NotContains(t, rendered, "config loaded successfully", "log rows must not render in a tiny window")
}
