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
		return model.joinWithBottomBars(model.libraryModel.Render(model.windowWidth, model.contentHeight()))
	case uiPlaylist:
		return model.joinWithBottomBars(model.playlistModel.Render(model.windowWidth, model.contentHeight()))
	case uiLogs:
		return model.joinWithBottomBars(model.logsModel.Render(model.windowWidth, model.contentHeight()))
	default:
		return ""
	}
}

// joinWithBottomBars stacks the progress bar and the footer below the content.
func (model *UIModel) joinWithBottomBars(content string) string {
	return lipgloss.JoinVertical(
		lipgloss.Left,
		content,
		model.progressBarModel.Render(model.windowWidth),
		model.footerModel.Render(model.windowWidth),
	)
}

// contentHeight is the window height left for the active component, above the bars.
func (model *UIModel) contentHeight() int {
	return model.windowHeight - model.progressBarModel.Height() - model.footerModel.Height()
}
