package notification

import (
	"charm.land/lipgloss/v2"
)

// Anchors renders and returns one bottom-right anchored layer per card, stacked vertically from the bottom up.
func (model *Model) Anchors(windowWidth int, windowHeight int) []*lipgloss.Layer {
	cards := model.renderCards(windowWidth)
	cardWidths := make([]int, 0, len(cards))
	cardHeights := make([]int, 0, len(cards))
	totalHeight := 0
	for _, card := range cards {
		cardWidth, cardHeight := lipgloss.Size(card)

		cardWidths = append(cardWidths, cardWidth)
		cardHeights = append(cardHeights, cardHeight)

		totalHeight += cardHeight
	}

	layers := make([]*lipgloss.Layer, 0, len(cards))
	cardsAboveHeight := 0
	for index, card := range cards {
		layers = append(layers, lipgloss.NewLayer(card).
			X(windowWidth-cardWidths[index]-screenPaddingWidth).
			Y(windowHeight-totalHeight+cardsAboveHeight).
			Z(zIndex))

		cardsAboveHeight += cardHeights[index]
	}

	return layers
}
