// Package box renders a rounded bordered box around a given content, with optional texts embedded in its bottom edge.
package box

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render wraps content in a rounded bordered box, embedding the bottom edge's texts. The content is sized to the box's
// inner area and top-aligned, so the border always closes.
func Render(content string, options Options) string {
	border := lipgloss.RoundedBorder()
	if bottom := renderBottomBorder(options.BottomTexts, options.Direction, options.Width-BorderWidth); bottom != "" {
		border.Bottom = bottom
	}

	sized := lipgloss.NewStyle().
		Width(options.Width - BorderWidth).
		Height(options.Height - BorderHeight).
		AlignVertical(lipgloss.Top).
		Render(content)

	return options.Border.Border(border).Render(sized)
}

// renderBottomBorder composes the full bottom edge with as many texts as fit.
func renderBottomBorder(bottomTexts []string, direction Direction, edgeWidth int) string {
	if len(bottomTexts) == 0 {
		return ""
	}

	widthUsedTotal := 0
	var renderedTextsWidths []int
	for index, text := range bottomTexts {
		// each rendered text costs its own width plus its two tee edges.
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
