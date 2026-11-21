package library

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the library browser.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		model.renderHeader(),
		lipgloss.JoinHorizontal(
			lipgloss.Left,
			model.renderGrid(windowWidth, windowHeight),
		),
	)

	return lipgloss.NewStyle().
		MaxWidth(windowWidth).
		MaxHeight(windowHeight).
		Padding(screenPaddingHeight, screenPaddingWidth).
		Render(content)
}

// renderHeader draws the screen title, separator, and subtitle.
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

	return model.renderCards(windowWidth, windowHeight)
}

// renderCards draws the card grid: the main card on the left and the album card on the right, both full height.
func (model *Model) renderCards(windowWidth int, windowHeight int) string {
	mainWidth, secondWidth, availableHeight := gridDimensions(windowWidth, windowHeight)

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		model.mainCard.card.Render(mainWidth, availableHeight),
		model.albumCard.Render(secondWidth, availableHeight),
	)
}

// gridDimensions resolves the card grid's widths and content height from the library's window size.
func gridDimensions(windowWidth int, windowHeight int) (mainWidth int, secondWidth int, cardHeight int) {
	availableWidth := windowWidth - screenPaddingWidth*2
	availableHeight := windowHeight - screenPaddingHeight*2 - headerHeight
	mainWidth = availableWidth * mainCardWidthPercent / 100

	return mainWidth, availableWidth - mainWidth, availableHeight
}
