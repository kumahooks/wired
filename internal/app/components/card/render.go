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
		Render(model.renderContent(width, height-borderHeight))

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

// renderContent draws the card's inner content: either its rows, or the empty-text hint when the card holds no rows.
func (model *Model) renderContent(width int, innerHeight int) string {
	if len(model.rows) == 0 {
		if model.emptyText == "" {
			return ""
		}

		return model.style.emptyText.Render(ansi.Wordwrap(model.emptyText, max(width-borderWidth, 0), " "))
	}

	return model.renderRows(width, innerHeight)
}

// renderRows draws the card's row lines, one per row, within a render window of the given inner height.
func (model *Model) renderRows(width int, innerHeight int) string {
	if len(model.rows) == 0 || innerHeight <= 0 {
		return ""
	}

	// the scroll offset advances here so the cursor's row always stays inside the rendered window.
	// TODO: this doesn't really smell good, tbh... but I'm not quite sure how to do this differently. Following bubbletea's
	// philosophy, this state shouldn't be changing when rendering the view.
	if model.focusedRow >= 0 {
		focusedRow := min(model.focusedRow, len(model.rows)-1)
		model.scrollOffset = ensureFocusedRowVisible(model.scrollOffset, focusedRow, len(model.rows), innerHeight)
	} else {
		model.scrollOffset = min(max(model.scrollOffset, 0), max(len(model.rows)-innerHeight, 0))
	}

	renderedRows := make([]string, 0, min(innerHeight, len(model.rows)))
	for index, row := range model.rows[model.scrollOffset:min(model.scrollOffset+innerHeight, len(model.rows))] {
		text := row.Text
		available := width - borderWidth - row.Indent*rowIndentWidth
		if ansi.StringWidth(text) > available {
			text = ansi.Truncate(text, max(available-1, 0), "…")
		}

		rowState := rowStateNormal
		// the cursor's highlight renders when the card is focused, or when the card opts into keeping it visible while unfocused.
		if model.focusedRow == model.scrollOffset+index && (model.focused || model.alwaysRenderCursor) {
			rowState = rowStateFocused
		}

		renderedRow := model.style.row(rowState).Render(text)

		// the indent pads outside the styled segment so the focused-row highlight does not stretch over the gutter.
		if row.Indent > 0 {
			renderedRow = strings.Repeat(" ", row.Indent*rowIndentWidth) + renderedRow
		}

		renderedRows = append(renderedRows, renderedRow)
	}

	return lipgloss.JoinVertical(lipgloss.Left, renderedRows...)
}
