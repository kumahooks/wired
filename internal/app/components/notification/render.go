package notification

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Render draws the notification cards, stacked vertically and aligned right.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	cards := model.renderCards(windowWidth)
	return lipgloss.JoinVertical(lipgloss.Right, cards...)
}

// renderCards renders every notification's card, wrapping each to the max card width for the window.
func (model *Model) renderCards(windowWidth int) []string {
	maxCardWidth := max(windowWidth/2, 1) - screenPaddingWidth

	cards := make([]string, 0, len(model.notifications))
	for _, notification := range model.notifications {
		cards = append(cards, model.renderCard(notification.message, maxCardWidth))
	}

	return cards
}

// renderCard wraps a message, clips it to maxContentHeight, and draws it with the card's rounded border.
func (model *Model) renderCard(message string, maxCardWidth int) string {
	wrappedMessage := lipgloss.Wrap(message, maxCardWidth-cardBorderWidth-cardPaddingWidth*2, "")

	lines := strings.Split(wrappedMessage, "\n")
	if len(lines) > maxContentHeight {
		lines = lines[:maxContentHeight]
	}

	body := model.style.content.Render(strings.Join(lines, "\n"))
	return model.style.card.MaxWidth(maxCardWidth).Render(body)
}
