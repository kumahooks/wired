package ui

import (
	"charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (model *UIModel) View() tea.View {
	view := tea.NewView(model.viewContent())
	view.AltScreen = true
	view.MouseMode = tea.MouseModeNone
	view.WindowTitle = model.config.Title

	return view
}

func (model *UIModel) viewContent() string {
	if model.windowWidth < minWindowWidth || model.windowHeight < minWindowHeight {
		return "the window is too small"
	}

	base := model.baseView()
	return model.composeOverlays(base)
}

// baseView renders the active state's view, without any overlay on top of it.
func (model *UIModel) baseView() string {
	switch model.state {
	case uiBootstrapping:
		return ""
	case uiInitializing:
		return model.initializationModel.Render(model.windowWidth, model.windowHeight)
	case uiLibrary:
		return model.joinWithFooter(
			model.libraryModel.Render(model.windowWidth, model.windowHeight-model.footerModel.Height()),
		)
	case uiPlaylist:
		return model.joinWithFooter(
			model.playlistModel.Render(model.windowWidth, model.windowHeight-model.footerModel.Height()),
		)
	case uiLibraryStats:
		return model.libraryStatsModel.Render(model.windowWidth, model.windowHeight)
	case uiLastfm:
		return model.lastfmModel.Render(model.windowWidth, model.windowHeight)
	default:
		return ""
	}
}

// joinWithFooter shrinks the content one line and stacks the footer below it.
func (model *UIModel) joinWithFooter(content string) string {
	return lipgloss.JoinVertical(lipgloss.Left, content, model.footerModel.Render(model.windowWidth))
}
