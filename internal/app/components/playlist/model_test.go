package playlist

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/testutil"
)

// testTrack builds an AudioFile keyed by its path.
func testTrack(path string) audio.AudioFile {
	return audio.AudioFile{
		Path:   path,
		Title:  "title of " + path,
		Artist: "artist",
		Album:  "album",
	}
}

// testTracks builds count distinct tracks with deterministic paths.
func testTracks(count int) []audio.AudioFile {
	tracks := make([]audio.AudioFile, 0, count)
	for index := range count {
		tracks = append(tracks, testTrack(fmt.Sprintf("/music/track%02d.flac", index+1)))
	}

	return tracks
}

// newTestModel returns a model with the default keymap and an idle player.
func newTestModel(t *testing.T) *Model {
	t.Helper()

	return New(testutil.DefaultKeyMap(t), &audio.Player{}, func(string) {})
}

// newPopulatedTestModel returns a model with three tracks already queued.
func newPopulatedTestModel(t *testing.T) *Model {
	t.Helper()

	model := newTestModel(t)
	model.PushBatch(testTracks(3))

	return model
}

// pressKey delegates a KeyPressMsg on the given code into HandleMessage.
func pressKey(model *Model, code rune) action.Action {
	return model.HandleMessage(tea.KeyPressMsg{Code: code, Text: string(code)})
}

// pressNamedKey delegates a non-printable KeyPressMsg, like tab or ctrl+r.
func pressNamedKey(model *Model, code rune, mod tea.KeyMod) action.Action {
	return model.HandleMessage(tea.KeyPressMsg{Code: code, Mod: mod})
}

func TestNewDefaults(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	assert.Empty(t, model.playlistQueue, "New must seed an empty queue")
	assert.Equal(t, PlayModeSequential, model.PlayMode(), "playback mode = %v, want sequential", model.PlayMode())
	assert.Equal(t, RepeatModeAll, model.RepeatMode(), "repeat mode = %v, want all", model.RepeatMode())

	rendered := model.playlistCard.card.Render(60, 10)
	assert.Contains(t, rendered, "the queue is empty~ enqueue tracks")
	assert.Contains(t, rendered, "queue · 0 tracks")
}

func TestPushAcceptsAndReturns(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	assert.True(t, model.Push(testTrack("/a.flac")), "first push of a path must be accepted")
	assert.False(t, model.Push(testTrack("/a.flac")), "a second push of the same path must be rejected")
	assert.Len(t, model.playlistQueue, 1)
}

func TestPushBatchRejectsDuplicatesWithinAndAcrossCalls(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	accepted, rejected, firstAccepted := model.PushBatch(testTracks(3))
	assert.Equal(t, 3, accepted)
	assert.Equal(t, 0, rejected)
	assert.Equal(t, "/music/track01.flac", firstAccepted.Path)

	batch := []audio.AudioFile{
		testTrack("/music/track01.flac"),
		testTrack("/music/track03.flac"),
		testTrack("/new.flac"),
	}
	accepted, rejected, firstAccepted = model.PushBatch(batch)
	assert.Equal(t, 1, accepted, "only /new.flac is not queued yet")
	assert.Equal(t, 2, rejected)
	assert.Equal(t, "/new.flac", firstAccepted.Path)
}

func TestPushBatchAllRejectedReturnsZeroedFirstAccepted(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.PushBatch(testTracks(2))

	_, _, firstAccepted := model.PushBatch([]audio.AudioFile{testTrack("/music/track01.flac")})

	assert.Equal(t, "", firstAccepted.Path)
}

func TestPushBatchBumpsQueueVersionOnMutation(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	versionBeforePush := model.queueVersion

	model.PushBatch(testTracks(2))
	assert.Greater(t, model.queueVersion, versionBeforePush, "accepted pushes must bump the queue version")

	versionBeforeEmptyPush := model.queueVersion
	model.PushBatch([]audio.AudioFile{testTrack("/music/track01.flac")})
	assert.Equal(t, versionBeforeEmptyPush, model.queueVersion, "a fully rejected push must not bump the queue version")
}

func TestReplaceTrackKeepsPositionAndSelection(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")
	model.playlistCard.cursor = 1
	model.playlistCard.cursorKey = "/music/track02.flac"
	pathsBefore := model.QueuePaths()

	refreshedTrack := testTrack("/music/track02.flac")
	refreshedTrack.Title = "edited title"

	model.ReplaceTrack(refreshedTrack)

	assert.Equal(t, pathsBefore, model.QueuePaths(), "replacing a track must not reorder the queue")
	assert.Equal(t, "/music/track02.flac", model.playedPath, "replacing a track must not drop the playing track")
	assert.Equal(t, 1, model.playlistCard.cursor, "the cursor must stay on the replaced track")
	assert.Equal(t, "/music/track02.flac", model.playlistCard.cursorKey)
	assert.Contains(t, model.playlistCard.card.Render(160, 10), "edited title")
}

func TestReplaceTrackMissingPathKeepsTheQueue(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	model.ReplaceTrack(testTrack("/missing.flac"))
	assert.Len(t, model.playlistQueue, 3)
}

func TestPopUnderCursor(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// pop from the middle: the cursor survives by key onto the row that took the popped row's place.
	model.playlistCard.cursor = 1
	popped, wasPopped := model.PopUnderCursor()
	require.True(t, wasPopped)
	assert.Equal(t, "/music/track02.flac", popped.Path)
	assert.Equal(
		t,
		"/music/track03.flac",
		model.playlistCard.cursorKey,
		"the cursor must follow the popped row's slot by key",
	)
	assert.Len(t, model.playlistQueue, 2)

	// pop the tail from the last remaining position: the cursor clamps.
	popped, wasPopped = model.PopUnderCursor()
	require.True(t, wasPopped)
	assert.Equal(t, "/music/track03.flac", popped.Path)
	assert.Len(t, model.playlistQueue, 1)

	popped, wasPopped = model.PopUnderCursor()
	require.True(t, wasPopped)
	assert.Equal(t, "/music/track01.flac", popped.Path)
	assert.Empty(t, model.playlistQueue)

	_, wasPopped = model.PopUnderCursor()
	assert.False(t, wasPopped, "popping from an empty queue must report no pop")
	assert.Equal(t, -1, model.playlistCard.cursor, "the cursor must deselect once the queue empties")
	assert.Empty(t, model.playlistCard.cursorKey)
}

func TestSelectedTrackPath(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	// the cursor seeds onto the first row after the rebuild.
	path, hasTrack := model.SelectedTrackPath()
	require.True(t, hasTrack)
	assert.Equal(t, "/music/track01.flac", path)

	// move the cursor down twice.
	model.moveCursorVertically(1)
	model.moveCursorVertically(1)
	path, hasTrack = model.SelectedTrackPath()
	require.True(t, hasTrack)
	assert.Equal(t, "/music/track03.flac", path)

	model.playlistCard.cursor = len(model.playlistQueue)
	_, hasTrack = model.SelectedTrackPath()
	assert.False(t, hasTrack, "a cursor past the queue must report no selection")
}

func TestFirstTrackPath(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	_, hasTrack := model.FirstTrackPath()
	assert.False(t, hasTrack, "an empty queue has no head")

	model.Push(testTrack("/a.flac"))
	path, hasTrack := model.FirstTrackPath()
	require.True(t, hasTrack)
	assert.Equal(t, "/a.flac", path)
}

func TestHandleMessageIgnoresNonKeyMessages(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	assert.Equal(t, action.NoAction{}, model.HandleMessage(tea.WindowSizeMsg{Width: 80, Height: 24}))
	assert.Equal(t, PlayModeSequential, model.PlayMode())
	assert.Len(t, model.playlistQueue, 3)
}

func TestClearEmptyQueueReturnsZero(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	assert.Equal(t, 0, model.Clear())
	assert.Len(t, model.playlistQueue, 0)
}

func TestClearEmptiesQueueAndResetsPlayingTrack(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")

	removedCount := model.Clear()
	assert.Equal(t, 3, removedCount)
	assert.Len(t, model.playlistQueue, 0)

	_, hasPlayingTrack := model.PlayingTrackPath()
	assert.False(t, hasPlayingTrack, "an emptied queue has no playing track")
	assert.Contains(t, model.Render(80, 24), queueLabel(0), "the queue label must render the emptied count")
	assert.Contains(t, model.Render(80, 24), emptyQueueHint, "the emptied queue must render the empty hint")

	// the cleared queue reports no track to advance to.
	_, hasTrack := model.AdvancePlayingTrack()
	assert.False(t, hasTrack, "advancing on a cleared queue must report no track")
}

func TestClearResetsCursorToUnselected(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	model.Clear()
	assert.Equal(t, -1, model.playlistCard.cursor)
	assert.Equal(t, "", model.playlistCard.cursorKey)

	// enqueueing after a clear rebuilds the cursor onto the first row.
	model.Push(testTrack("/music/track01.flac"))
	trackPath, _ := model.SelectedTrackPath()
	assert.Equal(t, "/music/track01.flac", trackPath)
}

func TestHandleMessageCyclesModes(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	pressNamedKey(model, '\t', 0)
	assert.Equal(t, PlayModeShuffle, model.PlayMode())
	assert.Contains(t, model.Render(80, 24), shuffleModeLabel, "the play mode label must render after cycling")

	pressNamedKey(model, '\t', 0)
	assert.Equal(t, PlayModeSingle, model.PlayMode())

	pressNamedKey(model, '\t', 0)
	assert.Equal(t, PlayModeSequential, model.PlayMode())

	model.CycleRepeatMode()
	assert.Equal(t, RepeatModeOff, model.RepeatMode())
	assert.Contains(t, model.Render(80, 24), repeatOffModeLabel, "the repeat mode label must render after cycling")
}

func TestHandleMessagePlayPauseReturnsAction(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	assert.Equal(t, action.PlayOrPauseAction{}, pressKey(model, 'p'))
	assert.Equal(t, action.NoAction{}, pressKey(model, 'P'), "play/pause loaded is global, not playlist-scoped")
}

func TestMoveCursorVerticallyWraps(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	model.moveCursorVertically(1)
	assert.Equal(t, "/music/track02.flac", model.playlistCard.cursorKey)

	model.moveCursorVertically(-2)
	assert.Equal(t, "/music/track03.flac", model.playlistCard.cursorKey)

	model.moveCursorVertically(1)
	assert.Equal(t, "/music/track01.flac", model.playlistCard.cursorKey)
}

func TestMoveCursorVerticallyOnEmptyQueueSeedsNothing(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	model.moveCursorVertically(1)
	assert.Equal(t, -1, model.playlistCard.cursor, "moving on an empty queue must leave the cursor unselected")
}

func TestRebuildCardReseedsUnknownCursorKey(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	model.playlistCard.cursorKey = "/gone.flac"
	model.rebuildCard()

	assert.Equal(t, 0, model.playlistCard.cursor, "an unresolved cursorKey must seed onto the first row")
	assert.Equal(t, "/music/track01.flac", model.playlistCard.cursorKey)
}

func TestSetPlayingTrackIsIdempotentOnSamePath(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeShuffle
	model.SetPlayingTrack("/music/track02.flac")
	orderAfterFirstSeed := model.shuffleOrder

	model.SetPlayingTrack("/music/track02.flac")
	assert.Equal(t, orderAfterFirstSeed, model.shuffleOrder, "re-seeding the same path must not regenerate the pass")
}

func TestSetPlayingTrackPinsShuffleSeed(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeShuffle

	model.SetPlayingTrack("/music/track02.flac")
	require.Equal(t, 0, model.shufflePosition)
	require.Equal(t, model.queueVersion, model.shuffleQueueVersion)
	require.Len(t, model.shuffleOrder, 3)
	assert.Equal(t, 1, model.shuffleOrder[0], "the played track's index must be pinned first in the pass")
}

func TestSetPlayingTrackUnknownPathReseedsUnpinned(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeShuffle

	model.SetPlayingTrack("/gone.flac")
	require.Len(t, model.shuffleOrder, 3)
	assert.ElementsMatch(t, []int{0, 1, 2}, model.shuffleOrder, "an unknown path seeds an unpinned perm of every index")
}

func TestAdvancePlayingTrackEmptyAndUnknownQueues(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	_, hasTrack := model.AdvancePlayingTrack()
	assert.False(t, hasTrack, "advancing on an empty queue must report no track")

	model.PushBatch(testTracks(3))
	_, hasTrack = model.AdvancePlayingTrack()
	assert.False(t, hasTrack, "advancing without a played track must report no track")
}

func TestAdvancePlayingTrackSequential(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.SetPlayingTrack("/music/track02.flac")

	next, hasTrack := model.AdvancePlayingTrack()
	require.True(t, hasTrack)
	assert.Equal(t, "/music/track03.flac", next.Path)
	assert.Equal(t, "/music/track03.flac", model.playedPath, "the advanced track becomes the played track")

	// repeat off stops at the tail.
	model.repeatMode = RepeatModeOff
	_, hasTrack = model.AdvancePlayingTrack()
	assert.False(t, hasTrack)

	// repeat all wraps onto the head.
	model.repeatMode = RepeatModeAll
	next, hasTrack = model.AdvancePlayingTrack()
	require.True(t, hasTrack)
	assert.Equal(t, "/music/track01.flac", next.Path)
}

func TestAdvancePlayingTrackSingle(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeSingle
	model.SetPlayingTrack("/music/track02.flac")

	next, hasTrack := model.AdvancePlayingTrack()
	require.True(t, hasTrack)
	assert.Equal(t, "/music/track02.flac", next.Path, "single mode replays the played track")

	// single with repeat off stops.
	model.repeatMode = RepeatModeOff
	_, hasTrack = model.AdvancePlayingTrack()
	assert.False(t, hasTrack)
	assert.Equal(t, "/music/track02.flac", model.playedPath, "a stopped advance must not move the played track")
}

func TestAdvancePlayingTrackShuffle(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeShuffle
	model.SetPlayingTrack("/music/track01.flac")

	// walk the whole pass: the played track is pinned first, so the next two must be the other indices in some order.
	visited := map[string]bool{"/music/track01.flac": true}
	for range 2 {
		walkedTrack, wasWalked := model.AdvancePlayingTrack()
		require.True(t, wasWalked)
		visited[walkedTrack.Path] = true
		assert.NotEqual(t, "/music/track01.flac", walkedTrack.Path, "the pinned track must not replay inside one pass")
	}
	assert.Len(t, visited, 3, "the pass must visit every queued track exactly once")

	// the pass is exhausted.
	model.repeatMode = RepeatModeOff
	_, wasEnded := model.AdvancePlayingTrack()
	assert.False(t, wasEnded)
}

func TestAdvancePlayingTrackShuffleWrapsWithFreshPass(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeShuffle
	model.SetPlayingTrack("/music/track01.flac")

	// exhaust the pass.
	lastPlayed := model.playedPath
	for range 2 {
		advanced, wasAdvanced := model.AdvancePlayingTrack()
		require.True(t, wasAdvanced)
		assert.NotEqual(t, lastPlayed, advanced.Path, "one pass must not repeat its tail back to back across the seam")
		lastPlayed = advanced.Path
	}

	nextTrack, hasTrack := model.AdvancePlayingTrack()
	require.True(t, hasTrack)
	assert.NotEqual(
		t,
		lastPlayed,
		nextTrack.Path,
		"a reseeded pass pins the played track last, so it must not replay immediately",
	)
	assert.Equal(t, nextTrack.Path, model.playedPath)
}

func TestAdvancePlayingTrackShuffleReseedsOnStalePass(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeShuffle
	model.SetPlayingTrack("/music/track01.flac")
	staleVersion := model.shuffleQueueVersion

	// mutate the queue behind the pass: the stale pass must reseed before walking.
	model.Push(testTrack("/music/extra.flac"))
	assert.NotEqual(t, staleVersion, model.queueVersion)

	next, hasTrack := model.AdvancePlayingTrack()
	require.True(t, hasTrack)
	assert.NotEqual(t, "/music/track01.flac", next.Path)
	assert.Equal(
		t,
		model.queueVersion,
		model.shuffleQueueVersion,
		"the walk must stamp the pass against the current queue version",
	)
	assert.Len(t, model.shuffleOrder, 4)
}

func TestPlayingTrackPath(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	_, hasTrack := model.PlayingTrackPath()
	assert.False(t, hasTrack, "no played track is recorded before the first play")

	model.SetPlayingTrack("/music/track02.flac")
	path, hasTrack := model.PlayingTrackPath()
	require.True(t, hasTrack)
	assert.Equal(t, "/music/track02.flac", path)
}

func TestPopUnderCursorWhilePlayingClampsShuffleAdvance(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeSequential
	model.SetPlayingTrack("/music/track01.flac")

	// pop the played track itself: advancing afterwards must report no track.
	model.playlistCard.cursor = 0
	_, wasPopped := model.PopUnderCursor()
	require.True(t, wasPopped)

	_, hasTrack := model.AdvancePlayingTrack()
	assert.False(t, hasTrack, "advancing from a popped played track must report no track")
}

func TestQueuePathsReturnsPlayOrder(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	assert.Equal(
		t,
		[]string{"/music/track01.flac", "/music/track02.flac", "/music/track03.flac"},
		model.QueuePaths(),
	)
}

func TestRestoreQueueReplacesTheQueue(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)

	accepted := model.RestoreQueue([]audio.AudioFile{
		testTrack("/new/a.flac"),
		testTrack("/new/b.flac"),
		testTrack("/new/b.flac"),
	})

	assert.Equal(t, 2, accepted, "duplicate paths must be rejected")
	assert.Equal(t, []string{"/new/a.flac", "/new/b.flac"}, model.QueuePaths())
	assert.Equal(t, PlayModeSequential, model.PlayMode(), "restoring the queue must not reset the modes")
}

func TestPlayModeKeyRoundTrips(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mode playMode
		key  string
	}{
		{name: "sequential", mode: PlayModeSequential, key: playModeSequentialKey},
		{name: "shuffle", mode: PlayModeShuffle, key: playModeShuffleKey},
		{name: "single", mode: PlayModeSingle, key: playModeSingleKey},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			source := newTestModel(t)
			source.playMode = test.mode

			restored := newTestModel(t)
			restored.RestoreModes(source.PlayModeKey(), source.RepeatModeKey())

			assert.Equal(t, source.PlayModeKey(), test.key)
			assert.Equal(t, test.mode, restored.PlayMode())
		})
	}
}

func TestRepeatModeKeyRoundTrips(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mode repeatMode
		key  string
	}{
		{name: "all", mode: RepeatModeAll, key: repeatModeAllKey},
		{name: "off", mode: RepeatModeOff, key: repeatModeOffKey},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			source := newTestModel(t)
			source.repeatMode = test.mode

			restored := newTestModel(t)
			restored.RestoreModes(source.PlayModeKey(), source.RepeatModeKey())

			assert.Equal(t, source.RepeatModeKey(), test.key)
			assert.Equal(t, test.mode, restored.RepeatMode())
		})
	}
}

func TestRestoreModesKeepsTheCurrentModesOnUnknownKeys(t *testing.T) {
	t.Parallel()

	model := newPopulatedTestModel(t)
	model.playMode = PlayModeSingle
	model.repeatMode = RepeatModeOff

	model.RestoreModes("sideways", "sometimes")

	assert.Equal(t, PlayModeSingle, model.PlayMode())
	assert.Equal(t, RepeatModeOff, model.RepeatMode())
}
