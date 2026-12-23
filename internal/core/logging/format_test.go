package logging

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormatLine(t *testing.T) {
	t.Parallel()

	log := Log{
		Timestamp: time.Date(2026, time.December, 22, 15, 4, 5, 123_000_000, time.UTC),
		Level:     LevelInfo,
		Message:   "config loaded successfully",
	}

	assert.Equal(t, "(22/12 15:04:05.123) [Info] config loaded successfully", FormatLine(log))
}

func TestFormatLineCombinesLevelWithOrigin(t *testing.T) {
	t.Parallel()

	log := Log{
		Timestamp: time.Date(2026, time.December, 22, 15, 4, 5, 123_000_000, time.UTC),
		Level:     LevelWarning,
		Origin:    "config:Load",
		Message:   "parse config file: boom",
	}

	assert.Equal(t, "(22/12 15:04:05.123) [Warning - config:Load] parse config file: boom", FormatLine(log))
}

func TestFormatLineLeavesBracketedMessageTextAlone(t *testing.T) {
	t.Parallel()

	log := Log{
		Timestamp: time.Date(2026, time.December, 22, 15, 4, 5, 123_000_000, time.UTC),
		Level:     LevelInfo,
		Message:   "[not an origin] text",
	}

	assert.Equal(t, "(22/12 15:04:05.123) [Info] [not an origin] text", FormatLine(log))
}

func TestFormatLineFlattensLineBreaks(t *testing.T) {
	t.Parallel()

	log := Log{
		Timestamp: time.Date(2026, time.December, 22, 15, 4, 5, 123_000_000, time.UTC),
		Level:     LevelInfo,
		Message:   "first\r\nsecond\nthird\rfourth",
	}

	assert.Equal(t, "(22/12 15:04:05.123) [Info] first second third fourth", FormatLine(log))
}
