package ui

import (
	"charm.land/lipgloss/v2"

	"wired/internal/app/components/dialog"
	"wired/internal/app/components/lastfm"
	"wired/internal/app/components/librarystats"
	"wired/internal/app/components/metatags"
	"wired/internal/app/components/musicbrainz"
	"wired/internal/app/components/onboarding"
	"wired/internal/app/components/whichkey"
)

// composeOverlays stacks every visible overlay on top of the base view.
//
// TODO: a new Compositor flattens and z-sorts the layer tree on every call, and View calls this once per frame.
// this *could* be problematic... if wired starts getting performance issues later on, it will be necessary to revisit this.
// for reference, crush avoids this by drawing into a uv.ScreenBuffer.
func (model *UIModel) composeOverlays(base string) string {
	if model.isOverlayOpen() {
		base = model.fogBase(base)
	}

	baseLayer := lipgloss.NewLayer(base)

	// whichkey is the "command palette" overlay. it basically maps all the currently available commands.
	if model.state != uiBootstrapping && model.state != uiInitializing && !model.isOverlayOpen() &&
		model.whichkeyModel.IsVisible() {
		baseLayer.AddLayers(whichkey.Anchor(
			model.whichkeyModel.Render(model.windowWidth, model.overlayWindowHeight()),
			model.windowWidth,
			model.overlayWindowHeight(),
		))
	}

	// notifications is a FIFO queue where UIModel can push notifications to and show to the user in an overlay.
	if model.notificationModel.HasActiveNotifications() {
		baseLayer.AddLayers(model.notificationModel.Anchors(model.windowWidth, model.overlayWindowHeight())...)
	}

	// the library stats overlay is a centered card.
	if model.openOverlay == overlayLibraryStats {
		baseLayer.AddLayers(librarystats.Anchor(
			model.libraryStatsModel.Render(model.windowWidth, model.overlayWindowHeight()),
			model.windowWidth,
			model.overlayWindowHeight(),
		))
	}

	// the last.fm overlay is a centered card.
	if model.openOverlay == overlayLastfm {
		baseLayer.AddLayers(lastfm.Anchor(
			model.lastfmModel.Render(model.windowWidth, model.overlayWindowHeight()),
			model.windowWidth,
			model.overlayWindowHeight(),
		))
	}

	// the metatags overlay is a centered card.
	if model.openOverlay == overlayMetatags {
		baseLayer.AddLayers(metatags.Anchor(
			model.metatagsModel.Render(model.windowWidth, model.overlayWindowHeight()),
			model.windowWidth,
			model.overlayWindowHeight(),
		))
	}

	// the MusicBrainz overlay is a centered card opened from the metatags overlay.
	if model.openOverlay == overlayMusicBrainz {
		baseLayer.AddLayers(musicbrainz.Anchor(
			model.musicBrainzModel.Render(model.windowWidth, model.overlayWindowHeight()),
			model.windowWidth,
			model.overlayWindowHeight(),
		))
	}

	// the onboarding card is a modal overlay shown once on startup.
	if model.openOverlay == overlayOnboarding {
		baseLayer.AddLayers(onboarding.Anchor(
			model.onboardingModel.Render(model.windowWidth, model.overlayWindowHeight()),
			model.windowWidth,
			model.overlayWindowHeight(),
		))
	}

	// the confirm dialog is a modal question rendered on top of every other overlay.
	if model.dialogModel.IsOpen() {
		baseLayer.AddLayers(dialog.Anchor(
			model.dialogModel.Render(),
			model.windowWidth,
			model.windowHeight,
		))
	}

	return lipgloss.NewCompositor(baseLayer).Render()
}

// isOverlayOpen reports whether one of the modal view overlays is currently shown.
func (model *UIModel) isOverlayOpen() bool {
	return model.openOverlay != overlayNone
}

// overlayWindowHeight is the height the bottom-anchored overlays live in, minus the footer's lines.
func (model *UIModel) overlayWindowHeight() int {
	if model.isFooterVisible() {
		return model.windowHeight - model.progressBarModel.Height() - model.footerModel.Height()
	}

	return model.windowHeight
}

// isFooterVisible reports whether the active state renders the footer bar.
func (model *UIModel) isFooterVisible() bool {
	return model.state == uiLibrary || model.state == uiPlaylist || model.state == uiLogs
}
