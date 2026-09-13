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

// renderCards draws the card grid: two side-by-side cards, each exactly half the available width, both full height.
func (model *Model) renderCards(windowWidth int, windowHeight int) string {
	availableWidth := windowWidth - screenPaddingWidth*2
	availableHeight := windowHeight - screenPaddingHeight*2 - headerHeight

	mainWidth := availableWidth / 2
	secondWidth := availableWidth - mainWidth

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		model.cards[0].card.Render(mainWidth, availableHeight),
		model.cards[1].card.Render(secondWidth, availableHeight),
	)
}
