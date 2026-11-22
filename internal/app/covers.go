package ui

import (
	tea "charm.land/bubbletea/v2"

	"wired/internal/core/audio"
	"wired/internal/core/cover"
)

// reconcileCovers matches the cover cache against the visible albums, queues missing lookups, transmits resolved covers
// the terminal does not hold, and evicts the least recently used covers.
func (model *UIModel) reconcileCovers() tea.Cmd {
	commands := model.drainRetiredCoverImages()
	commands = append(commands, model.planCoverWork()...)
	commands = append(commands, model.drainRetiredCoverImages()...)

	return tea.Batch(commands...)
}

// planCoverWork applies the reconcile plan for the current view and returns its load and transmission commands.
func (model *UIModel) planCoverWork() []tea.Cmd {
	if model.state != uiLibrary {
		return nil
	}

	catalog := model.libraryModel.Catalog()
	if catalog == nil || (len(catalog.Artists) == 0 && len(catalog.Albums) == 0) {
		return nil
	}

	supported := model.terminalFeatures.SupportsKittyGraphics()
	cellPixelWidth, cellPixelHeight := model.terminalFeatures.CellPixelSize()
	if !supported || cellPixelWidth <= 0 || cellPixelHeight <= 0 {
		if model.libraryModel.SetCoverSupport(false) {
			model.invalidateCoverTransmissions()
		}

		return nil
	}

	coverSupportChanged := model.libraryModel.SetCoverSupport(true)
	cellSizeChanged := model.coverManager.ConfigureCellSize(cellPixelWidth, cellPixelHeight)
	if coverSupportChanged || cellSizeChanged {
		model.invalidateCoverTransmissions()
	}

	visibleAlbums := model.libraryModel.VisibleAlbums()
	loadTargets := make([]cover.LoadTarget, 0, len(visibleAlbums))
	for _, albumEntry := range visibleAlbums {
		loadTargets = append(loadTargets, cover.LoadTarget{
			AlbumKey:   albumEntry.Key,
			TrackPaths: albumEntry.TrackPaths(),
		})
	}

	plan := model.coverManager.Reconcile(loadTargets)
	for _, albumKey := range plan.Evicted {
		model.libraryModel.ClearCoverImage(albumKey)
	}

	var commands []tea.Cmd

	for _, target := range plan.Loads {
		commands = append(commands, coverLoadCommand(model.orchestratorContext, target))
	}

	coverColumns, coverRows := model.libraryModel.CoverCellSize()
	for _, transmission := range plan.Transmissions {
		commands = append(commands, coverTransmitCommand(transmission, coverColumns, coverRows))
	}

	return commands
}

// drainRetiredCoverImages returns the delete command for retired images that have no write in flight.
func (model *UIModel) drainRetiredCoverImages() []tea.Cmd {
	imageIDs := model.coverManager.TakeRetiredImageIDs()
	if len(imageIDs) == 0 {
		return nil
	}

	return []tea.Cmd{deleteCoverImagesCommand(imageIDs)}
}

// invalidateCoverTransmissions starts a new transmission generation and drops every terminal bitmap record.
func (model *UIModel) invalidateCoverTransmissions() {
	model.coverManager.InvalidateTransmissions()
	model.libraryModel.ResetCoverImages()
}

// adoptCatalog swaps the library's catalog and resets the cover cache so a scan re-reads the art inputs.
func (model *UIModel) adoptCatalog(catalog *audio.Catalog) {
	model.libraryModel.SetCatalog(catalog)
	model.coverManager.Reset()
	model.libraryModel.ResetCoverImages()
}
