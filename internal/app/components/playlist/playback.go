package playlist

import (
	"math/rand/v2"

	"wired/internal/core/audio"
)

// SetPlayingTrack records the track the user chose to play, the base the queue advances from.
func (model *Model) SetPlayingTrack(filePath string) {
	if filePath == model.playedPath {
		return
	}

	model.playedPath = filePath
	if model.playMode == PlayModeShuffle {
		model.seedShuffleOrder()
	}

	model.rebuildCard()
}

// ClearPlayingTrack drops the recorded played track, clearing the queue card's playing highlight.
func (model *Model) ClearPlayingTrack() {
	if model.playedPath == "" {
		return
	}

	model.playedPath = ""
	model.rebuildCard()
}

// Clear empties the playlist queue, resets the playing track, and returns how many tracks were removed.
func (model *Model) Clear() int {
	removedCount := len(model.playlistQueue)
	if removedCount == 0 {
		return 0
	}

	model.playlistQueue = nil
	model.playedPath = ""
	model.shuffleOrder = nil
	model.shufflePosition = noShufflePosition
	model.queueVersion++
	model.playlistCard.cursor = -1
	model.playlistCard.cursorKey = ""
	model.rebuildCard()

	return removedCount
}

// seedShuffleOrder reseeds the shuffle pass with the played track pinned at the front.
func (model *Model) seedShuffleOrder() {
	model.shuffleOrder = model.shuffledOrderAround(model.playedPath, false)
	model.shufflePosition = 0
	model.shuffleQueueVersion = model.queueVersion
}

// reseedShufflePass reseeds the shuffle pass with the played track pinned last.
func (model *Model) reseedShufflePass() {
	model.shuffleOrder = model.shuffledOrderAround(model.playedPath, true)
	model.shufflePosition = noShufflePosition
	model.shuffleQueueVersion = model.queueVersion
}

// shuffledOrderAround builds a shuffle pass of the queue's indices, either pinning the played track's index first or last.
func (model *Model) shuffledOrderAround(playedPath string, pinnedLast bool) []int {
	playedTrackIndex := model.indexOfPath(playedPath)
	if playedTrackIndex < 0 {
		return rand.Perm(len(model.playlistQueue))
	}

	otherTracks := make([]int, 0, len(model.playlistQueue)-1)
	for trackIndex := range model.playlistQueue {
		if trackIndex != playedTrackIndex {
			otherTracks = append(otherTracks, trackIndex)
		}
	}

	rand.Shuffle(len(otherTracks), func(i, j int) {
		otherTracks[i], otherTracks[j] = otherTracks[j], otherTracks[i]
	})

	pinnedIndex := playedTrackIndex
	if pinnedLast {
		return append(otherTracks, playedTrackIndex)
	}

	return append([]int{pinnedIndex}, otherTracks...)
}

// AdvancePlayingTrack resolves the track after the played one, respecting repeat modes, and records it as the newly played track.
func (model *Model) AdvancePlayingTrack() (audio.AudioFile, bool) {
	if len(model.playlistQueue) == 0 {
		return audio.AudioFile{}, false
	}

	playedIndex := model.indexOfPath(model.playedPath)
	if playedIndex < 0 {
		return audio.AudioFile{}, false
	}

	var nextTrack audio.AudioFile
	var hasTrack bool
	previousPath := model.playedPath

	switch model.playMode {
	// in single play mode, only the current track must be replayed.
	case PlayModeSingle:
		// with repeat mode off, it should stop playing after the current track ends.
		if model.repeatMode != RepeatModeAll {
			return audio.AudioFile{}, false
		}

		nextTrack = model.playlistQueue[playedIndex].audioFile
		hasTrack = true
	// in shuffle play mode, the next track is picked from the shuffled "deck".
	case PlayModeShuffle:
		nextTrack, hasTrack = model.nextShuffleTrack()
	// fallback to sequential mode, which just finds the very next track in the queue.
	default:
		nextTrack, hasTrack = model.nextSequentialTrack(playedIndex)
	}

	if hasTrack {
		model.playedPath = nextTrack.Path
		if nextTrack.Path != previousPath {
			model.rebuildCard()
		}
	}

	return nextTrack, hasTrack
}

// nextSequentialTrack returns the track after the played one of the sequential queue.
func (model *Model) nextSequentialTrack(playedIndex int) (audio.AudioFile, bool) {
	nextIndex := playedIndex + 1
	if nextIndex >= len(model.playlistQueue) {
		if model.repeatMode != RepeatModeAll {
			return audio.AudioFile{}, false
		}

		nextIndex = 0
	}

	return model.playlistQueue[nextIndex].audioFile, true
}

// nextShuffleTrack returns the next track of the shuffled queue.
func (model *Model) nextShuffleTrack() (audio.AudioFile, bool) {
	if model.shuffleQueueVersion != model.queueVersion {
		model.reseedShufflePass()
	}

	nextPosition := model.shufflePosition + 1
	if nextPosition < len(model.shuffleOrder) {
		nextTrack := model.playlistQueue[model.shuffleOrder[nextPosition]].audioFile
		model.shufflePosition = nextPosition

		return nextTrack, true
	}

	if model.repeatMode != RepeatModeAll {
		return audio.AudioFile{}, false
	}

	model.reseedShufflePass()
	return model.nextShuffleTrack()
}

// PlayingTrackPath returns the recorded played track's file path, or false when none was recorded.
func (model *Model) PlayingTrackPath() (string, bool) {
	if model.playedPath == "" {
		return "", false
	}

	return model.playedPath, true
}

// indexOfPath returns the queue index of the track at the given file path.
func (model *Model) indexOfPath(filePath string) int {
	for index, trackEntry := range model.playlistQueue {
		if trackEntry.audioFile.Path == filePath {
			return index
		}
	}

	return -1
}
