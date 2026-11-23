package metatags

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"wired/internal/core/measure"
)

// Render draws the file metatags overlay card.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	windowWidth = max(windowWidth, 0)
	windowHeight = max(windowHeight, 0)

	contentWidth := min(metatagsCardWidth, max(windowWidth-frameOverhead, 0))
	contentHeight := max(windowHeight-frameVerticalOverhead, 0)

	content := model.renderSmallWindow(contentWidth)
	if contentWidth == metatagsCardWidth {
		fullContent := model.renderContent(contentWidth)
		if measure.Fits(fullContent, contentWidth, contentHeight) {
			content = fullContent
		}
	}

	card := model.style.frame.Width(contentWidth + frameOverhead).Render(content)
	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(card)
}

// renderContent composes the centered header, the two cards, and the left-aligned button row.
func (model *Model) renderContent(contentWidth int) string {
	header := lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(model.renderHeader())

	trackCard := model.renderCard(trackCardTitle, model.trackRows, labelColumnWidth, contentWidth)
	releaseCard := model.renderCard(releaseCardTitle, model.releaseRows, labelColumnWidth, contentWidth)
	buttons := lipgloss.NewStyle().PaddingLeft(buttonRowLeftPadding).Render(model.renderButtonsRow())

	return lipgloss.JoinVertical(lipgloss.Left, header, trackCard, releaseCard, buttons)
}

// renderHeader draws the screen title, separator, and subtitle.
func (model *Model) renderHeader() string {
	headerTitle := model.style.header.Render(headerTitle)
	headerSeparator := model.style.headerSeparator.Render(headerSeparator)
	headerSubtitle := model.style.headerSubtitle.Render(headerSubtitle)

	return headerTitle + headerSeparator + headerSubtitle
}

// renderSmallWindow draws the fallback message for a window that cannot fit the cards.
func (model *Model) renderSmallWindow(contentWidth int) string {
	wrappedMessage := ansi.Wordwrap(smallWindowText, max(contentWidth, 0), " ")
	return model.style.muted.Width(max(contentWidth, 0)).Align(lipgloss.Center).Render(wrappedMessage)
}

// renderCard wraps the titled rows in a bordered box.
func (model *Model) renderCard(title string, rows []tagRow, labelWidth int, contentWidth int) string {
	innerWidth := max(contentWidth-borderWidth, 0)
	lines := make([]string, 0, len(rows)+1)
	lines = append(lines, model.style.cardTitle.Render(title))

	for _, row := range rows {
		lines = append(lines, model.renderRowLines(row, labelWidth, innerWidth)...)
	}

	return model.style.card.Width(contentWidth).Render(strings.Join(lines, "\n"))
}

// renderRowLines draws a "{label} {value}" row. A value that fits is right-aligned.
func (model *Model) renderRowLines(row tagRow, labelWidth int, innerWidth int) []string {
	valueWidth := max(innerWidth-labelWidth, 1)
	valueLines := model.valueLines(row.value, valueWidth)
	lines := make([]string, 0, len(valueLines))

	for index, valueLine := range valueLines {
		label := strings.Repeat(" ", labelWidth)
		if index == 0 {
			label = model.style.rowLabel.Width(labelWidth).Render(row.label)
		}

		lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, label, valueLine))
	}

	return lines
}

// valueLines draws a row's values. A single-line value is right-aligned to the card's inner border.
func (model *Model) valueLines(value string, width int) []string {
	if value == "" {
		return []string{model.style.empty.Width(width).Align(lipgloss.Right).Render(emptyValueText)}
	}

	if lipgloss.Width(value) <= width {
		return []string{model.style.rowValue.Width(width).Align(lipgloss.Right).Render(value)}
	}

	wrappedLines := strings.Split(ansi.Wordwrap(value, width, " "), "\n")
	lines := make([]string, 0, len(wrappedLines))
	for _, wrappedLine := range wrappedLines {
		line := ansi.Truncate(strings.TrimRight(wrappedLine, " "), width, "...")
		lines = append(lines, model.style.rowValue.Width(width).Render(line))
	}

	return lines
}

// renderButtonsRow draws the action buttons.
func (model *Model) renderButtonsRow() string {
	visibleButtons := model.visibleButtons()
	focusedPosition := model.clampedCursorPosition()
	buttonsRendering := make([]string, 0, len(visibleButtons)*2)

	for position, visibleButton := range visibleButtons {
		if position > 0 {
			buttonsRendering = append(buttonsRendering, buttonSpacing)
		}

		if position == focusedPosition {
			buttonsRendering = append(buttonsRendering, model.style.buttonFocused.Render(visibleButton.label))
			continue
		}

		buttonsRendering = append(buttonsRendering, model.style.buttonBlurred.Render(visibleButton.label))
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, buttonsRendering...)
}
