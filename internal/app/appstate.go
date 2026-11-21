package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"wired/internal/core/appstate"
	"wired/internal/core/audio"
)

// appStateSnapshot reads the application state that is persisted across runs.
func (model *UIModel) appStateSnapshot() appstate.State {
	playingPath, _ := model.playlistModel.PlayingTrackPath()

	return appstate.State{
		Volume:           model.player.Volume(),
		VolumeBeforeMute: model.player.VolumeBeforeMute(),
		PlayMode:         model.playlistModel.PlayModeKey(),
		RepeatMode:       model.playlistModel.RepeatModeKey(),
		Queue:            model.playlistModel.QueuePaths(),
		PlayingPath:      playingPath,
		Playing:          playingPath != "" && model.player.HasTrack() && !model.player.IsPaused(),
	}
}

// requestAppStateSave marks the state dirty and queues the debounce tick for Update to drain into its batch.
func (model *UIModel) requestAppStateSave() {
	model.appStateLoaded = true
	model.appStateRevision++
	model.appStateSaveCmds = append(model.appStateSaveCmds, appStateSaveTickCommand(model.appStateRevision))
}

// drainAppStateSaveCmds hands over the queued state save ticks and resets the queue.
func (model *UIModel) drainAppStateSaveCmds() []tea.Cmd {
	commands := model.appStateSaveCmds
	model.appStateSaveCmds = nil

	return commands
}

// FlushAppState writes the final application state.
func (model *UIModel) FlushAppState() error {
	if !model.appStateLoaded {
		return nil
	}

	model.appStateRevision++

	return model.appStateStore.Close(model.appStateRevision, model.appStateSnapshot())
}

// restoreAppState applies the persisted volume and modes, then the queue and playback when restoreQueue is true, resolving
// the queue paths against the library. It returns the command that restores the loaded track's playback, if any.
func (model *UIModel) restoreAppState(state *appstate.State, restoreQueue bool) tea.Cmd {
	model.player.RestoreVolume(state.Volume, state.VolumeBeforeMute)
	model.footerModel.SetVolume(model.player.Volume())
	model.playlistModel.RestoreModes(state.PlayMode, state.RepeatMode)

	if !restoreQueue {
		return nil
	}

	restoredTracks := make([]audio.AudioFile, 0, len(state.Queue))
	for _, filePath := range state.Queue {
		audioFile, isKnownTrack := model.library.File[filePath]
		if !isKnownTrack {
			continue
		}

		restoredTracks = append(restoredTracks, *audioFile)
	}

	acceptedCount := model.playlistModel.RestoreQueue(restoredTracks)
	if droppedCount := len(state.Queue) - acceptedCount; droppedCount > 0 {
		model.PushNotification(
			fmt.Sprintf("%d queued %s no longer in the library", droppedCount, trackCountNoun(droppedCount)),
		)
	}

	if state.PlayingPath == "" {
		return nil
	}

	var playingTrack audio.AudioFile
	var hasPlayingTrack bool

	for _, audioFile := range restoredTracks {
		if audioFile.Path == state.PlayingPath {
			playingTrack = audioFile
			hasPlayingTrack = true

			break
		}
	}

	if !hasPlayingTrack {
		return nil
	}

	// A dead player cannot hold the restored track, so the playing state is cleared and the correction persisted.
	if playerError := model.player.Err(); playerError != nil {
		model.PushNotification(fmt.Sprintf("playback is unavailable x_x: %v", playerError))
		model.setPlaybackToIdle()
		model.requestAppStateSave()

		return nil
	}

	model.playlistModel.SetPlayingTrack(playingTrack.Path)

	if state.Playing {
		return playbackToggleCommand(model.player, playingTrack.Path, audio.TrackTitle(&playingTrack), true)
	}

	return playbackLoadPausedCommand(model.player, playingTrack.Path, audio.TrackTitle(&playingTrack))
}
