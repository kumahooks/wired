package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/appstate"
	"wired/internal/core/audio"
	"wired/internal/core/testutil"
)

const testToneTrackPath = "testdata/test_tone.wav"

func TestAppStateSnapshotCapturesVolumeQueueModesAndPlayingPath(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player.RestoreVolume(0, 65)
	model.playlistModel.Push(audio.AudioFile{Path: "/music/a.flac"})
	model.playlistModel.SetPlayingTrack("/music/a.flac")
	model.playlistModel.CyclePlayMode()
	model.playlistModel.CycleRepeatMode()

	snapshot := model.appStateSnapshot()

	assert.Equal(t, 0, snapshot.Volume)
	assert.Equal(t, 65, snapshot.VolumeBeforeMute)
	assert.Equal(t, "shuffle", snapshot.PlayMode)
	assert.Equal(t, "off", snapshot.RepeatMode)
	assert.Equal(t, []string{"/music/a.flac"}, snapshot.Queue)
	assert.Equal(t, "/music/a.flac", snapshot.PlayingPath)
	assert.False(t, snapshot.Playing, "a player without a held track is not playing")
}

func TestAppStateSnapshotFollowsThePlayerPauseState(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)
	model.playlistModel.Push(audio.AudioFile{Path: testToneTrackPath})
	model.playlistModel.SetPlayingTrack(testToneTrackPath)

	_, err := model.player.Play(testToneTrackPath)
	require.NoError(t, err)

	snapshot := model.appStateSnapshot()
	assert.True(t, snapshot.Playing, "a loaded playing track must persist as playing")

	_, err = model.player.Play(testToneTrackPath)
	require.NoError(t, err)

	snapshot = model.appStateSnapshot()
	assert.False(t, snapshot.Playing, "a paused track must persist as paused")
	assert.Equal(t, testToneTrackPath, snapshot.PlayingPath)
}

func TestHandleAppStateLoadResultMessageRestoresState(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	seedLibraryTrack(model, "/music/a.flac")

	command := model.handleAppStateLoadResultMessage(appStateLoadResultMessage{
		state: &appstate.State{
			Volume:           0,
			VolumeBeforeMute: 60,
			PlayMode:         "shuffle",
			RepeatMode:       "off",
			Queue:            []string{"/music/a.flac", "/music/gone.flac"},
			PlayingPath:      "/music/a.flac",
		},
		restoreQueue: true,
	})

	assert.Nil(t, command, "a dead player must not spawn a playback command")
	assert.True(t, model.appStateLoaded, "the load must arm the exit flush")
	assert.Equal(t, 0, model.player.Volume())
	assert.Equal(t, 60, model.player.VolumeBeforeMute())
	assert.Contains(t, testutil.StripANSI(model.footerModel.Render(80)), "0%")
	assert.Equal(t, []string{"/music/a.flac"}, model.playlistModel.QueuePaths())
	assert.Equal(t, "shuffle", model.playlistModel.PlayModeKey())
	assert.Equal(t, "off", model.playlistModel.RepeatModeKey())

	_, hasPlayingTrack := model.playlistModel.PlayingTrackPath()
	assert.False(t, hasPlayingTrack, "a dead player must not keep a phantom playing track")

	flattened := flattenRender(testutil.StripANSI(model.notificationModel.Render(80, 24)))
	assert.Contains(t, flattened, "1 queued track no longer in the library")
}

func TestHandleAppStateLoadResultMessageRestoresPlayingPlayback(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)
	seedLibraryTrack(model, testToneTrackPath)

	command := model.handleAppStateLoadResultMessage(appStateLoadResultMessage{
		state: &appstate.State{
			Volume:      55,
			Queue:       []string{testToneTrackPath},
			PlayingPath: testToneTrackPath,
			Playing:     true,
		},
		restoreQueue: true,
	})
	require.NotNil(t, command, "a playing session must spawn the playback command")

	message := executeCmd(t, command)
	result, ok := message.(playbackResultMessage)
	require.True(t, ok, "the restore command produced %T, want playbackResultMessage", message)
	assert.Equal(t, testToneTrackPath, result.filePath)
	assert.True(t, result.isNextTrack, "a restored play is not a manual play")

	model.handlePlaybackResultMessage(result)
	assert.Contains(t, testutil.StripANSI(model.footerModel.Render(80)), "Playing")
}

func TestHandleAppStateLoadResultMessageRestoresPausedPlayback(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player = newLivePlayerForTest(t)
	seedLibraryTrack(model, testToneTrackPath)

	command := model.handleAppStateLoadResultMessage(appStateLoadResultMessage{
		state: &appstate.State{
			Volume:      55,
			Queue:       []string{testToneTrackPath},
			PlayingPath: testToneTrackPath,
		},
		restoreQueue: true,
	})
	require.NotNil(t, command, "a paused session must spawn the paused-load command")

	message := executeCmd(t, command)
	result, ok := message.(playbackLoadPausedResultMessage)
	require.True(t, ok, "the restore command produced %T, want playbackLoadPausedResultMessage", message)
	require.NoError(t, result.err)

	model.handlePlaybackLoadPausedResultMessage(result)

	assert.True(t, model.player.HasTrack(), "the paused restore must load the track")
	assert.True(t, model.player.IsPaused(), "the paused restore must hold the track paused")
	assert.Contains(t, testutil.StripANSI(model.footerModel.Render(80)), "Paused")
}

func TestHandleAppStateSaveTickMessageWritesTheSnapshot(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player.SetVolume(37)
	model.playlistModel.Push(audio.AudioFile{Path: "/music/a.flac"})
	model.playlistModel.CyclePlayMode()
	model.playlistModel.CycleRepeatMode()

	model.requestAppStateSave()
	require.Equal(t, uint64(1), model.appStateRevision)

	assert.Nil(
		t,
		model.handleAppStateSaveTickMessage(appStateSaveTickMessage{revision: 0}),
		"a stale revision must not write",
	)

	command := model.handleAppStateSaveTickMessage(appStateSaveTickMessage{revision: 1})
	require.NotNil(t, command)

	message := executeCmd(t, command)
	result, ok := message.(appStateSaveResultMessage)
	require.True(t, ok, "the save command produced %T, want appStateSaveResultMessage", message)
	require.NoError(t, result.err)

	state, err := model.appStateStore.Load()
	require.NoError(t, err)
	require.NotNil(t, state)
	assert.Equal(t, 37, state.Volume)
	assert.Equal(t, []string{"/music/a.flac"}, state.Queue)
	assert.Equal(t, "shuffle", state.PlayMode)
	assert.Equal(t, "off", state.RepeatMode)
}

func TestFlushAppStateSkipsTheWriteBeforeTheRestorePoint(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.player.SetVolume(50)

	require.NoError(t, model.FlushAppState())

	state, err := model.appStateStore.Load()
	require.NoError(t, err)
	assert.Nil(t, state, "a flush before the restore point must not create a state file")

	model.requestAppStateSave()
	require.NoError(t, model.FlushAppState())

	state, err = model.appStateStore.Load()
	require.NoError(t, err)
	require.NotNil(t, state)
	assert.Equal(t, 50, state.Volume)
}

func TestPlaylistModeKeyPressQueuesAStateSave(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)
	model.setState(uiPlaylist)

	playModeKey := model.playlistModel.PlayModeKey()
	_, command := model.Update(tea.KeyPressMsg{Code: tea.KeyTab})

	assert.NotEqual(t, playModeKey, model.playlistModel.PlayModeKey(), "tab must cycle the play mode")
	assert.NotNil(t, command, "the mode change must queue its save tick")
	assert.Equal(t, uint64(1), model.appStateRevision)
}

func TestTogglePlayModeActionQueuesAStateSave(t *testing.T) {
	t.Parallel()

	model := newTestUI(t)

	model.handleComponentAction(action.TogglePlayModeAction{})

	assert.Equal(t, "shuffle", model.playlistModel.PlayModeKey())
	assert.Equal(t, uint64(1), model.appStateRevision)
}
