package initializing

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/logging"
)

func appendLogs(logger *logging.Logger, count int) {
	for index := range count {
		logger.Append(logging.LevelInfo, "", fmt.Sprintf("line-%d", index))
	}
}

func TestMoveLogScrollClampsToTailAndHead(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		logCount       int
		startAnchored  bool
		startAnchor    uint64
		deltas         []int
		wantFollowTail bool
		wantAnchor     uint64
	}{
		{name: "fewer lines than viewport clamps at tail", logCount: 2, deltas: []int{-1}, wantFollowTail: true},
		{name: "empty buffer clamps at tail", logCount: 0, deltas: []int{-1, 1}, wantFollowTail: true},
		{
			name:           "scroll down below tail clamps at tail",
			logCount:       maxVisibleLogLines + 3,
			deltas:         []int{-1},
			wantFollowTail: true,
		},
		{
			name:       "scroll up past head clamps at oldest",
			logCount:   maxVisibleLogLines + 3,
			deltas:     []int{2, 5},
			wantAnchor: 0,
		},
		{
			name:           "scroll down from head reaches tail",
			logCount:       maxVisibleLogLines + 3,
			startAnchored:  true,
			startAnchor:    0,
			deltas:         []int{-5},
			wantFollowTail: true,
		},
		{
			name:          "scroll down within buffer moves anchor",
			logCount:      maxVisibleLogLines + 3,
			startAnchored: true,
			startAnchor:   0,
			deltas:        []int{-1, -1},
			wantAnchor:    2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model, logger := newTestModel(t)
			appendLogs(logger, test.logCount)
			if test.startAnchored {
				model.followTail = false
				model.logAnchor = test.startAnchor
			}

			for _, delta := range test.deltas {
				model.moveLogScroll(delta)
			}

			assert.Equal(t, test.wantFollowTail, model.followTail)
			if test.wantFollowTail {
				assert.Zero(t, model.logAnchor)
			} else {
				assert.Equal(t, test.wantAnchor, model.logAnchor)
			}
		})
	}
}

func TestHandleMessageScrollKeysMoveViewport(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendLogs(logger, maxVisibleLogLines+2)

	model.HandleMessage(tea.KeyPressMsg{Code: 'k', Text: "k"})
	assert.False(t, model.followTail, "scroll up should lift the viewport from the tail")
	assert.Equal(t, uint64(1), model.logAnchor)

	model.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"})
	assert.True(t, model.followTail, "scroll down should return to the tail")
}

func TestMoveLogScrollJumps(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendLogs(logger, maxVisibleLogLines+4)

	model.moveLogScrollToHead()
	assert.False(t, model.followTail)
	assert.Equal(t, uint64(0), model.logAnchor, "head jump should anchor at the oldest line")

	model.moveLogScrollToTail()
	assert.True(t, model.followTail, "tail jump should follow the tail")

	model.moveLogScrollToHead()
	assert.False(t, model.followTail)
	assert.Equal(t, uint64(0), model.logAnchor, "head jump from any position should land at the oldest line")
}

func TestHandleMessageGgSequenceAndTailJump(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendLogs(logger, maxVisibleLogLines+4)

	model.HandleMessage(tea.KeyPressMsg{Code: 'G', Text: "G"})
	assert.True(t, model.followTail, "G should jump to the tail")

	model.HandleMessage(tea.KeyPressMsg{Code: 'g', Text: "g"})
	assert.True(t, model.followTail, "single g should only arm the sequence")
	assert.True(t, model.pendingTopKey)

	model.HandleMessage(tea.KeyPressMsg{Code: 'k', Text: "k"})
	assert.False(t, model.followTail)
	assert.Equal(t, uint64(3), model.logAnchor)
	model.HandleMessage(tea.KeyPressMsg{Code: 'g', Text: "g"})
	model.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"})
	assert.True(t, model.followTail, "other keys between g presses should disarm the sequence")
	assert.False(t, model.pendingTopKey)

	model.HandleMessage(tea.KeyPressMsg{Code: 'g', Text: "g"})
	model.HandleMessage(tea.KeyPressMsg{Code: 'g', Text: "g"})
	assert.False(t, model.followTail, "consecutive gg should jump to the head")
	assert.Equal(t, uint64(0), model.logAnchor)
}

func TestVisibleLogRowsRespectsScrollAnchor(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendLogs(logger, maxVisibleLogLines+2)
	model.moveLogScrollToHead()

	entries := model.visibleLogs()
	rows := model.visibleLogRows(entries)

	assert.Len(t, rows, maxVisibleLogLines)
	require.NotEmpty(t, entries)
	assert.Equal(t, "line-0", entries[0].Message)
	assert.Contains(t, rows[0], "line-0", "viewport should start at the oldest line when fully scrolled up")
}

func TestVisibleLogEntriesAnchorWhenNewEntriesAppend(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendLogs(logger, maxVisibleLogLines+4)
	model.moveLogScroll(2)

	require.False(t, model.followTail)
	require.Equal(t, uint64(2), model.logAnchor)

	logger.Append(logging.LevelInfo, "", "late line")

	entries := model.visibleLogs()
	require.Len(t, entries, maxVisibleLogLines)
	assert.Equal(t, "line-2", entries[0].Message)
	assert.Equal(t, "line-6", entries[len(entries)-1].Message)
}

func TestRenderDoesNotMutateScrollState(t *testing.T) {
	t.Parallel()

	model, logger := newTestModel(t)
	appendLogs(logger, maxVisibleLogLines+4)
	model.moveLogScroll(2)

	followTailBefore := model.followTail
	anchorBefore := model.logAnchor

	rendered := model.Render(80, 24)

	assert.NotEmpty(t, rendered)
	assert.Equal(t, followTailBefore, model.followTail)
	assert.Equal(t, anchorBefore, model.logAnchor)
}
