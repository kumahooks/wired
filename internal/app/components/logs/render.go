package logs

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the logs screen.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		model.renderHeader(),
		model.renderCard(windowWidth, windowHeight),
	)

	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Padding(1, 2).Render(content)
}

// renderHeader draws the screen title, separator, and subtitle.
func (model *Model) renderHeader() string {
	headerTitle := model.style.header.Render(headerTitle)
	headerSeparator := model.style.headerSeparator.Render(headerSeparator)
	headerSubtitle := model.style.headerSubtitle.Render(headerSubtitle)

	return headerTitle + headerSeparator + headerSubtitle
}

// renderCard draws the log card, or the fallback message when the window cannot fit the layout.
func (model *Model) renderCard(windowWidth int, windowHeight int) string {
	if windowWidth < minWindowWidth || windowHeight < minWindowHeight {
		wrappedMessage := ansi.Wordwrap(smallWindowText, max(windowWidth, 0), " ")
		return model.style.muted.Width(max(windowWidth, 0)).Align(lipgloss.Center).Render(wrappedMessage)
	}

	availableWidth := windowWidth - screenPaddingWidth*2
	availableHeight := windowHeight - screenPaddingHeight*2 - headerHeight

	return model.card.Render(availableWidth, availableHeight)
}
