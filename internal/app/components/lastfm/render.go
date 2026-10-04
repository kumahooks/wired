package lastfm

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the last.fm view centered in the terminal.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	content := lipgloss.JoinVertical(lipgloss.Center, model.renderHeader(), model.renderGrid(windowWidth, windowHeight))

	placed := lipgloss.Place(windowWidth, windowHeight, lipgloss.Center, lipgloss.Center, content)
	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(placed)
}

// renderHeader draws the screen title, separator, and subtitle.
func (model *Model) renderHeader() string {
	headerTitle := model.style.header.Render(headerTitle)
	headerSeparator := model.style.headerSeparator.Render(headerSeparator)
	headerSubtitle := model.style.headerSubtitle.Render(headerSubtitle)

	return headerTitle + headerSeparator + headerSubtitle
}

func (model *Model) renderGrid(windowWidth int, windowHeight int) string {
	if windowWidth < compactGridWidth || windowHeight < compactGridHeight {
		wrappedMessage := ansi.Wordwrap(smallWindowText, max(windowWidth, 0), " ")
		return model.style.muted.Width(max(windowWidth, 0)).Align(lipgloss.Center).Render(wrappedMessage)
	}

	return model.renderButtonsRow()
}

// renderButtonsRow draws the action buttons.
func (model *Model) renderButtonsRow() string {
	buttonsRendering := make([]string, 0, len(model.buttons)*2)

	for position, button := range model.buttons {
		if position > 0 {
			buttonsRendering = append(buttonsRendering, buttonSpacing)
		}

		if position == model.cursorPosition {
			buttonsRendering = append(buttonsRendering, model.style.buttonFocused.Render(button.label))
		} else {
			buttonsRendering = append(buttonsRendering, model.style.buttonBlurred.Render(button.label))
		}
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, buttonsRendering...)
}
