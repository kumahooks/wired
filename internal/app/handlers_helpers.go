package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"wired/internal/app/components/footer"
	"wired/internal/app/components/library"
	"wired/internal/core/audio"
)

// showInitializationScreen flips the UI from the silent bootstrapping state to the initialization screen.
func (model *UIModel) showInitializationScreen() {
	if model.state == uiBootstrapping {
		model.setState(uiInitializing)
		model.openOnboardingIfPending()
	}
}

// toggleOnboarding opens the onboarding card, or closes it when already open.
func (model *UIModel) toggleOnboarding() {
	if model.openOverlay == overlayOnboarding {
		model.setOpenOverlay(overlayNone)
		return
	}

	if model.openOverlay != overlayNone {
		return
	}

	model.onboardingModel.Open()
	model.setOpenOverlay(overlayOnboarding)
}

// openOnboardingIfPending shows the onboarding card once per session, unless the user opted out in the config.
func (model *UIModel) openOnboardingIfPending() {
	if model.onboardingShown || !model.config.ShowOnboarding {
		return
	}

	model.onboardingShown = true
	model.onboardingModel.Open()
	model.setOpenOverlay(overlayOnboarding)
}

// applyThemeToComponents rebuilds every component's style from the UIModel's current theme.
func (model *UIModel) applyThemeToComponents() {
	model.initializationModel.ApplyTheme(model.theme)
	model.libraryStatsModel.ApplyTheme(model.theme)
	model.libraryModel.ApplyTheme(model.theme)
	model.playlistModel.ApplyTheme(model.theme)
	model.logsModel.ApplyTheme(model.theme)
	model.lastfmModel.ApplyTheme(model.theme)
	model.metatagsModel.ApplyTheme(model.theme)
	model.musicBrainzModel.ApplyTheme(model.theme)
	model.whichkeyModel.ApplyTheme(model.theme)
	model.notificationModel.ApplyTheme(model.theme)
	model.dialogModel.ApplyTheme(model.theme)
	model.onboardingModel.ApplyTheme(model.theme)
	model.footerModel.ApplyTheme(model.theme)
	model.progressBarModel.ApplyTheme(model.theme)
}

// applyIconModeToComponents pushes the config's Nerd Font preference into every component that renders icons.
func (model *UIModel) applyIconModeToComponents() {
	model.whichkeyModel.SetNerdFont(model.config.NerdFont)
	model.footerModel.SetNerdFont(model.config.NerdFont)
}

// applyKeyMapToComponents pushes the UIModel's current keymap to every component that renders or matches keys.
func (model *UIModel) applyKeyMapToComponents() {
	model.initializationModel.ApplyKeyMap(model.keyMap)
	model.libraryStatsModel.ApplyKeyMap(model.keyMap)
	model.libraryModel.ApplyKeyMap(model.keyMap)
	model.playlistModel.ApplyKeyMap(model.keyMap)
	model.logsModel.ApplyKeyMap(model.keyMap)
	model.lastfmModel.ApplyKeyMap(model.keyMap)
	model.metatagsModel.ApplyKeyMap(model.keyMap)
	model.musicBrainzModel.ApplyKeyMap(model.keyMap)
	model.dialogModel.ApplyKeyMap(model.keyMap)
	model.onboardingModel.ApplyKeyMap(model.keyMap)
	model.whichkeyModel.SetBindings(model.commandBindingsFor(model.state))
	model.whichkeyModel.ApplyCloseKeybinding(model.keyMap.GoBack)
}

// enqueueTargetResolution carries what one enqueue attempt found before the playlist is touched.
type enqueueTargetResolution struct {
	subject        string            // subject is the display name the copy addresses (a title, an album, an artist).
	candidateFiles []audio.AudioFile // candidateFiles are the value-copied candidates to append.
	failure        string            // failure is the failure copy, set when the attempt resolved to nothing.
	resolved       bool              // resolved reports whether the target named anything, whether queue-able or not.
}

// notifyPlaylistEnqueue notifies about one playlist enqueue attempt.
func (model *UIModel) notifyPlaylistEnqueue(
	clearedCount int,
	resolution enqueueTargetResolution,
	queued int,
	rejected int,
) {
	if clearedCount == 0 {
		switch {
		case len(resolution.candidateFiles) == 1 && queued == 0:
			model.PushNotification(fmt.Sprintf("%s is already in the queue", resolution.subject))
		case len(resolution.candidateFiles) > 1 && queued == 0:
			model.PushNotification(fmt.Sprintf("every track from %s is already in the queue", resolution.subject))
		case len(resolution.candidateFiles) > 1 && rejected > 0:
			model.PushNotification(
				fmt.Sprintf(
					"queued %d %s from %s, %d %s already in the queue",
					queued,
					trackCountNoun(queued),
					resolution.subject,
					rejected,
					trackCountNoun(rejected),
				),
			)
		case len(resolution.candidateFiles) > 1:
			model.PushNotification(
				fmt.Sprintf("queued %d %s from %s", queued, trackCountNoun(queued), resolution.subject),
			)
		case queued == 1:
			model.PushNotification(fmt.Sprintf("queued %s", resolution.subject))
		default:
			model.PushNotification("there is nothing under the cursor to enqueue w_w")
		}

		return
	}

	model.PushNotification(
		fmt.Sprintf(
			"cleared %d %s and queued %d %s from %s",
			clearedCount,
			trackCountNoun(clearedCount),
			len(resolution.candidateFiles),
			trackCountNoun(len(resolution.candidateFiles)),
			resolution.subject,
		),
	)
}

// resolvePlaylistEnqueueTarget resolves the library's enqueue target by its kind.
func (model *UIModel) resolvePlaylistEnqueueTarget(target library.EnqueueTarget) enqueueTargetResolution {
	switch target.Kind {
	case library.EnqueueArtist:
		return model.resolvePlaylistEnqueueArtist(target.Value)
	case library.EnqueueAlbum:
		return model.resolvePlaylistEnqueueAlbum(target.Value)
	default:
		return model.resolvePlaylistEnqueueTrack(target.Value)
	}
}

// resolvePlaylistEnqueueArtist resolves the artist addressed by the given key into its whole catalog, in album order.
func (model *UIModel) resolvePlaylistEnqueueArtist(artistKey string) enqueueTargetResolution {
	artistEntry := model.findCatalogArtist(artistKey)
	if artistEntry == nil {
		return enqueueTargetResolution{failure: "the artist under the cursor is not in the library w_w"}
	}

	var candidateFiles []audio.AudioFile
	for _, albumEntry := range artistEntry.Albums {
		for _, audioFile := range albumEntry.Files {
			candidateFiles = append(candidateFiles, *audioFile)
		}
	}

	if len(candidateFiles) == 0 {
		return enqueueTargetResolution{failure: fmt.Sprintf("%s has no tracks to queue", artistEntry.Name)}
	}

	return enqueueTargetResolution{subject: artistEntry.Name, candidateFiles: candidateFiles, resolved: true}
}

// resolvePlaylistEnqueueAlbum resolves the album addressed by the given key into its whole track list.
func (model *UIModel) resolvePlaylistEnqueueAlbum(albumKey string) enqueueTargetResolution {
	albumEntry := model.findCatalogAlbum(albumKey)
	if albumEntry == nil {
		return enqueueTargetResolution{failure: "the album under the cursor is not in the library w_w"}
	}

	if len(albumEntry.Files) == 0 {
		return enqueueTargetResolution{failure: fmt.Sprintf("%s has no tracks to queue", albumEntry.Name)}
	}

	candidateFiles := make([]audio.AudioFile, 0, len(albumEntry.Files))
	for _, audioFile := range albumEntry.Files {
		candidateFiles = append(candidateFiles, *audioFile)
	}

	return enqueueTargetResolution{subject: albumEntry.Name, candidateFiles: candidateFiles, resolved: true}
}

// resolvePlaylistEnqueueTrack resolves the track at the given path into its single value copy.
func (model *UIModel) resolvePlaylistEnqueueTrack(filePath string) enqueueTargetResolution {
	audioFile, isKnownTrack := model.library.File[filePath]
	if !isKnownTrack {
		return enqueueTargetResolution{failure: "the track under the cursor is not in the library w_w"}
	}

	return enqueueTargetResolution{
		subject:        audio.TrackTitle(audioFile),
		candidateFiles: []audio.AudioFile{*audioFile},
		resolved:       true,
	}
}

// selectedTrackPath returns the file path under the active view's cursor, when the selection resolves to a track.
func (model *UIModel) selectedTrackPath() (string, bool) {
	switch model.state {
	case uiLibrary:
		return model.libraryModel.SelectedTrackPath()
	case uiPlaylist:
		return model.playlistModel.SelectedTrackPath()
	default:
		return "", false
	}
}

// playbackToggleForResolvedTrack resolves the audio file of a track path and hands the playback call to playbackToggleCommand.
func (model *UIModel) playbackToggleForResolvedTrack(trackPath string) tea.Cmd {
	audioFile, isKnownTrack := model.library.File[trackPath]
	if !isKnownTrack {
		model.PushNotification("the selected track is not in the library w_w")
		return nil
	}

	if playerError := model.player.Err(); playerError != nil {
		model.PushNotification(fmt.Sprintf("playback is unavailable x_x: %v", playerError))
		return nil
	}

	return playbackToggleCommand(model.player, trackPath, audio.TrackTitle(audioFile), false)
}

// stopPlaybackAndScrobble stops the player when it holds the given track, scrobbling it on its listened time before the
// player drops the track, and resets the footer to idle.
func (model *UIModel) stopPlaybackAndScrobble(trackPath string) tea.Cmd {
	if trackPath == "" {
		return nil
	}

	scrobbleCmd := model.scrobbleStopCommand(playedSecondsToDuration(model.player.PlayedSeconds()))

	model.invalidateMusicBrainzProposal()
	model.player.Stop()
	model.playlistModel.SetPlayingTrack("")
	model.footerModel.SetMode(footer.ModeIdle)
	model.footerModel.SetTrackTitle("")
	model.resetProgressBar()

	return scrobbleCmd
}

// findCatalogAlbum returns the catalog's album entry with the given key, or nil.
// TODO: this is O(n), in case this doesn't scale well, it's better to design this either against a map or use the fact
// the albums are sorted by name and do a binary search.
func (model *UIModel) findCatalogAlbum(albumKey string) *audio.AlbumEntry {
	for _, albumEntry := range model.libraryModel.Catalog().Albums {
		if albumEntry.Key == albumKey {
			return albumEntry
		}
	}

	return nil
}

// findCatalogArtist returns the catalog's artist entry with the given key, or nil.
// TODO: this is O(n), in case this doesn't scale well, it's better to design this either against a map or use the fact
// the artists are sorted by name and do a binary search.
func (model *UIModel) findCatalogArtist(artistKey string) *audio.ArtistEntry {
	for _, artistEntry := range model.libraryModel.Catalog().Artists {
		if artistEntry.Key == artistKey {
			return artistEntry
		}
	}

	return nil
}

// trackCountNoun returns the noun for a track count, singular or plural.
func trackCountNoun(count int) string {
	if count == 1 {
		return "track"
	}

	return "tracks"
}

// playedSecondsToDuration converts the listened seconds into a duration.
func playedSecondsToDuration(playedSeconds float64) time.Duration {
	return time.Duration(playedSeconds * float64(time.Second))
}
