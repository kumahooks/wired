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

// renderRows draws the card's row lines, one per row, within a render window of the given inner height. When the card
// carries column definitions, the column header line renders once above the window and the window height shrinks by it.
func (model *Model) renderRows(width int, innerHeight int) string {
	if len(model.rows) == 0 || innerHeight <= 0 {
		return ""
	}

	rowsWindowHeight := innerHeight
	if len(model.columnHeaders) > 0 {
		rowsWindowHeight--
	}
	if rowsWindowHeight <= 0 {
		return ""
	}

	// the scroll offset advances here so the cursor's row always stays inside the rendered window.
	// TODO: this doesn't really smell good, tbh... but I'm not quite sure how to do this differently. Following bubbletea's
	// philosophy, this state shouldn't be changing when rendering the view.
	if model.focusedRow >= 0 {
		focusedRow := min(model.focusedRow, len(model.rows)-1)
		model.scrollOffset = ensureFocusedRowVisible(model.scrollOffset, focusedRow, len(model.rows), rowsWindowHeight)
	} else {
		model.scrollOffset = min(max(model.scrollOffset, 0), max(len(model.rows)-rowsWindowHeight, 0))
	}

	columnWidths := model.columnCellWidths(rowWidthFor(Row{}, width))
	renderedRows := make([]string, 0, min(rowsWindowHeight, len(model.rows)))
	for index, row := range model.rows[model.scrollOffset:min(model.scrollOffset+rowsWindowHeight, len(model.rows))] {
		rowState := rowStateNormal
		// the cursor's highlight renders when the card is focused, or when the card opts into keeping it visible while unfocused.
		if model.focusedRow == model.scrollOffset+index && (model.focused || model.alwaysRenderCursor) {
			rowState = rowStateFocused
		}

		// the indent pads outside the styled segment so the focused-row highlight does not stretch over the gutter.
		renderedRow := model.style.row(rowState, row.VisualStyle).Render(model.renderRowBody(row, width, columnWidths))
		if row.Indent > 0 {
			renderedRow = strings.Repeat(" ", row.Indent*rowIndentWidth) + renderedRow
		}

		renderedRows = append(renderedRows, renderedRow)
	}

	if len(model.columnHeaders) > 0 {
		return lipgloss.JoinVertical(
			lipgloss.Left,
			model.renderColumnHeaders(columnWidths),
			strings.Join(renderedRows, "\n"),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left, renderedRows...)
}

// renderColumnHeaders draws the column header line, with each header cell truncated to its column's width.
func (model *Model) renderColumnHeaders(columnWidths []int) string {
	headerCells := make([]string, 0, len(model.columnHeaders))
	for columnIndex, cellWidth := range columnWidths {
		label := ""
		if columnIndex < len(model.columnHeaders) {
			label = model.columnHeaders[columnIndex]
		}

		if ansi.StringWidth(label) > cellWidth {
			label = ansi.Truncate(label, max(cellWidth-1, 0), "…")
		}

		headerCells = append(headerCells, model.style.columnHeader.Width(cellWidth).Render(label))
	}

	return strings.Join(headerCells, columnCellGap)
}

// renderColumnRow draws one column row, with each cell truncated to its column's width.
func (model *Model) renderColumnRow(row Row, columnWidths []int) string {
	body := make([]string, 0, len(row.Columns))
	for columnIndex, cellWidth := range columnWidths {
		cellText := ""
		if columnIndex < len(row.Columns) {
			cellText = row.Columns[columnIndex]
		}

		if ansi.StringWidth(cellText) > cellWidth {
			cellText = ansi.Truncate(cellText, max(cellWidth-1, 0), "…")
		}

		body = append(body, lipgloss.NewStyle().Width(cellWidth).Render(cellText))
	}

	return strings.Join(body, columnCellGap)
}

// columnCellWidths resolves each column's width in display columns from relative weight percents, against the width available
// to the row's body once the gaps between cells are taken out. Columns past their cap are clamped and the freed width flows
// into the absorbing columns, in proportion to their percents.
func (model *Model) columnCellWidths(availableWidth int) []int {
	if len(model.columnWidthPercents) == 0 {
		return nil
	}

	percentTotal := 0
	for _, percent := range model.columnWidthPercents {
		percentTotal += percent
	}
	if percentTotal <= 0 {
		return nil
	}

	cellsWidth := max(availableWidth-(len(model.columnWidthPercents)-1)*columnHeaderCellGap, 0)
	widths := make([]int, len(model.columnWidthPercents))
	widthUsed := 0
	for columnIndex, percent := range model.columnWidthPercents {
		widths[columnIndex] = cellsWidth * percent / percentTotal
		widthUsed += widths[columnIndex]
	}

	if remainder := cellsWidth - widthUsed; remainder > 0 {
		widths[len(widths)-1] += remainder
	}

	model.distributeColumnOverflow(widths)

	return widths
}

// distributeColumnOverflow clamps every column above its cap and hands the freed width to the absorbing columns.
func (model *Model) distributeColumnOverflow(widths []int) {
	overflow := 0
	for columnIndex := range widths {
		if columnIndex >= len(model.columnConstraints) {
			continue
		}

		maxWidth := model.columnConstraints[columnIndex].MaxWidth
		if maxWidth > 0 && widths[columnIndex] > maxWidth {
			overflow += widths[columnIndex] - maxWidth
			widths[columnIndex] = maxWidth
		}
	}
	if overflow == 0 {
		return
	}

	absorbPercentTotal := 0
	for columnIndex := range widths {
		if model.columnAbsorbsOverflow(columnIndex) {
			absorbPercentTotal += model.columnWidthPercents[columnIndex]
		}
	}
	if absorbPercentTotal <= 0 {
		return
	}

	overflowUsed := 0
	lastAbsorber := -1
	for columnIndex := range widths {
		if !model.columnAbsorbsOverflow(columnIndex) {
			continue
		}

		share := overflow * model.columnWidthPercents[columnIndex] / absorbPercentTotal
		widths[columnIndex] += share
		overflowUsed += share
		lastAbsorber = columnIndex
	}

	if lastAbsorber >= 0 {
		widths[lastAbsorber] += overflow - overflowUsed
	}
}

// columnAbsorbsOverflow reports whether the column receives the width freed by the other columns' caps.
func (model *Model) columnAbsorbsOverflow(columnIndex int) bool {
	return columnIndex < len(model.columnConstraints) && model.columnConstraints[columnIndex].AbsorbsOverflow
}

// renderRowBody draws one row's text, with a single text line for plain rows, or the column cell line for column rows.
func (model *Model) renderRowBody(row Row, width int, columnWidths []int) string {
	if len(row.Columns) == 0 {
		text := row.Text
		available := rowWidthFor(row, width)
		if ansi.StringWidth(text) > available {
			text = ansi.Truncate(text, max(available-1, 0), "…")
		}

		return text
	}

	return model.renderColumnRow(row, columnWidths)
}

// rowWidthFor resolves the width available to a row's body: the card's inner width minus the indent gutter.
func rowWidthFor(row Row, width int) int {
	return width - borderWidth - row.Indent*rowIndentWidth
}
