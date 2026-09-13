package card

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the card with the bottom texts embedded in the bottom border, wrapping the row content.
func (model *Model) Render(width int, height int) string {
	cardBorder := lipgloss.RoundedBorder()
	if bottom := renderBottomBorder(model.bottomTexts, model.bottomTextsDirection, width-borderWidth); bottom != "" {
		cardBorder.Bottom = bottom
	}

	content := lipgloss.NewStyle().
		Width(width - borderWidth).
		Height(height - borderHeight).
		AlignVertical(lipgloss.Top).
		Render(model.renderRows(width, height-borderHeight))

	if model.focused {
		return model.style.cardFocused.Border(cardBorder).Render(content)
	}

	return model.style.card.Border(cardBorder).Render(content)
}

// renderBottomBorder composes the full bottom edge with as many texts as fit.
func renderBottomBorder(bottomTexts []string, direction BottomBorderTextsDirection, edgeWidth int) string {
	if len(bottomTexts) == 0 {
		return ""
	}

	// each rendered text costs its own width plus its two tee edges.
	widthUsedTotal := 0
	var renderedTextsWidths []int
	for index, text := range bottomTexts {
		widthCost := ansi.StringWidth(text) + bottomBorderEdgesWidth
		if index > 0 {
			widthCost++
		}

		if widthUsedTotal+widthCost+bottomBorderMinLeftSize+bottomBorderMinRightSize > edgeWidth {
			break
		}

		widthUsedTotal += widthCost
		renderedTextsWidths = append(renderedTextsWidths, widthCost)
	}
	if widthUsedTotal == 0 {
		return ""
	}

	widthLeft := edgeWidth - widthUsedTotal
	bottomBorderText := make([]string, 0, len(renderedTextsWidths)*2+bottomBorderEdgesWidth)
	switch direction {
	case RightToLeft:
		bottomBorderText = append(
			bottomBorderText,
			strings.Repeat(bottomBorderCharacter, widthLeft-bottomBorderMinLeftSize),
		)
		bottomBorderText = append(bottomBorderText, renderBottomTexts(bottomTexts[:len(renderedTextsWidths)])...)
		bottomBorderText = append(bottomBorderText, strings.Repeat(bottomBorderCharacter, bottomBorderMinRightSize))
	case LeftToRight:
		bottomBorderText = append(bottomBorderText, strings.Repeat(bottomBorderCharacter, bottomBorderMinLeftSize))
		bottomBorderText = append(bottomBorderText, renderBottomTexts(bottomTexts[:len(renderedTextsWidths)])...)
		bottomBorderText = append(
			bottomBorderText,
			strings.Repeat(bottomBorderCharacter, widthLeft-bottomBorderMinRightSize),
		)
	}

	return strings.Join(bottomBorderText, "")
}

// renderBottomTexts renders each text within tee-shaped "gates".
func renderBottomTexts(texts []string) []string {
	renderedTexts := make([]string, 0, len(texts))
	for index, text := range texts {
		if index > 0 {
			renderedTexts = append(renderedTexts, bottomBorderCharacter)
		}

		renderedTexts = append(renderedTexts, bottomBorderLeftEdge+text+bottomBorderRightEdge)
	}

	return renderedTexts
}

// renderRows draws the card's inner content, one line per row, within a render window of the given inner height.
func (model *Model) renderRows(width int, innerHeight int) string {
	if len(model.rows) == 0 || innerHeight <= 0 {
		return ""
	}

	focusedRow := min(max(model.focusedRow, 0), len(model.rows)-1)

	// the scroll offset advances here so the cursor's row always stays inside the rendered window.
	model.scrollOffset = ensureFocusedRowVisible(model.scrollOffset, focusedRow, len(model.rows), innerHeight)

	renderedRows := make([]string, 0, min(innerHeight, len(model.rows)))
	for _, row := range model.rows[model.scrollOffset:min(model.scrollOffset+innerHeight, len(model.rows))] {
		text := row.Text
		available := width - borderWidth - row.Indent*rowIndentWidth
		if ansi.StringWidth(text) > available {
			text = ansi.Truncate(text, max(available-1, 0), "…")
		}

		renderedRow := model.style.row(row.State).Render(text)

		// the indent pads outside the styled segment so the focused-row highlight does not stretch over the gutter.
		if row.Indent > 0 {
			renderedRow = strings.Repeat(" ", row.Indent*rowIndentWidth) + renderedRow
		}

		renderedRows = append(renderedRows, renderedRow)
	}

	return lipgloss.JoinVertical(lipgloss.Left, renderedRows...)
}
