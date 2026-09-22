package playlist

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the playlist browser.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		model.renderHeader(),
		lipgloss.JoinHorizontal(lipgloss.Left, model.renderGrid(windowWidth, windowHeight)),
	)

	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Padding(1, 2).Render(content)
}

func (model *Model) renderHeader() string {
	headerTitle := model.style.header.Render(headerTitle)
	headerSeparator := model.style.headerSeparator.Render(headerSeparator)
	headerSubtitle := model.style.headerSubtitle.Render(headerSubtitle)

	return headerTitle + headerSeparator + headerSubtitle
}

func (model *Model) renderGrid(windowWidth int, windowHeight int) string {
	if windowWidth < minWindowWidth || windowHeight < minWindowHeight {
		wrappedMessage := ansi.Wordwrap(smallWindowText, max(windowWidth, 0), " ")
		return model.style.muted.Width(max(windowWidth, 0)).Align(lipgloss.Center).Render(wrappedMessage)
	}

	availableWidth := windowWidth - screenPaddingWidth*2
	availableHeight := windowHeight - screenPaddingHeight*2 - headerHeight

	return model.playlistCard.card.Render(availableWidth, availableHeight)
}
