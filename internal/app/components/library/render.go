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
			model.renderGrid(windowWidth, windowHeight),
		),
	)

	return lipgloss.NewStyle().
		MaxWidth(windowWidth).
		MaxHeight(windowHeight).
		Padding(screenPaddingVertically, screenPaddingHorizontally).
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

	return model.renderCard(windowWidth, windowHeight)
}

func (model *Model) renderCard(windowWidth int, windowHeight int) string {
	content := lipgloss.NewStyle().
		Width((windowWidth - borderWidth*2 - screenPaddingHorizontally*2) / 2).
		Height(windowHeight - cardVerticalOverhead - screenPaddingVertically*2).
		AlignVertical(lipgloss.Top).
		Render("www")

	return model.style.card.Render(content)
}
