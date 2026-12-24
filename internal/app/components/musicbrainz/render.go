package musicbrainz

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"wired/internal/core/measure"
	"wired/internal/core/metatagfields"
)

// Render draws the MusicBrainz overlay card.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	windowWidth = max(windowWidth, 0)
	windowHeight = max(windowHeight, 0)

	if model.mode != reviewMode {
		return model.renderLoadingCard(windowWidth, windowHeight)
	}

	contentWidth := min(model.naturalContentWidth(), max(windowWidth-frameOverhead, 0))
	contentHeight := max(windowHeight-frameVerticalOverhead, 0)

	content := model.renderSmallWindow(contentWidth)
	if contentWidth >= minCardContentWidth {
		fullContent := model.renderContent(contentWidth)
		if measure.Fits(fullContent, contentWidth, contentHeight) {
			content = fullContent
		}
	}

	card := model.style.frame.Width(contentWidth + frameOverhead).Render(content)
	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(card)
}

// renderLoadingCard draws a small frame holding the MusicBrainz lookup status.
func (model *Model) renderLoadingCard(windowWidth int, windowHeight int) string {
	statusLine := model.style.muted.Render(fmt.Sprintf("%s (%d/%d)", loadingText, model.attempt, model.totalAttempts))
	content := lipgloss.JoinVertical(lipgloss.Center, statusLine, model.spinner.View())
	contentWidth := min(lipgloss.Width(content), max(windowWidth-frameOverhead, 0))
	contentHeight := max(windowHeight-frameVerticalOverhead, 0)

	if !measure.Fits(content, contentWidth, contentHeight) {
		content = model.renderSmallWindow(contentWidth)
	}

	card := model.style.frame.Width(contentWidth + frameOverhead).Render(content)
	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(card)
}

// naturalContentWidth returns the width the review card needs, between the base and max card widths.
func (model *Model) naturalContentWidth() int {
	naturalWidth := max(baseCardWidth, lipgloss.Width(model.renderHeader()))
	naturalWidth = max(naturalWidth, lipgloss.Width(model.renderButtonsRow())+buttonRowLeftPadding)

	rowChromeWidth := borderWidth + labelColumnWidth + fieldValueLeftPadding + reviewDiffOverheadWidth()
	for _, diff := range model.diffs {
		valueWidth := max(lipgloss.Width(reviewOldValue(diff)), lipgloss.Width(diff.field.NewValue))
		naturalWidth = max(naturalWidth, rowChromeWidth+valueWidth)
	}

	return min(naturalWidth, maxCardWidth)
}

// renderSmallWindow draws the fallback message for a window that cannot fit the cards.
func (model *Model) renderSmallWindow(contentWidth int) string {
	wrappedMessage := ansi.Wordwrap(smallWindowText, max(contentWidth, 0), " ")
	return model.style.muted.Width(max(contentWidth, 0)).Align(lipgloss.Center).Render(wrappedMessage)
}

// renderContent composes the header, the active mode content, and the button row aligned to the left.
func (model *Model) renderContent(contentWidth int) string {
	header := lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(model.renderHeader())

	innerWidth := max(contentWidth-borderWidth, 0)
	valueWidth := model.reviewValueWidth(innerWidth)

	rows := []string{header}

	if trackCard := model.renderReviewCard(
		trackCardTitle,
		metatagfields.TrackCard,
		contentWidth,
		valueWidth,
	); trackCard != "" {
		rows = append(rows, trackCard)
	}

	if releaseCard := model.renderReviewCard(
		releaseCardTitle,
		metatagfields.ReleaseCard,
		contentWidth,
		valueWidth,
	); releaseCard != "" {
		rows = append(rows, releaseCard)
	}

	buttons := lipgloss.NewStyle().PaddingLeft(buttonRowLeftPadding).Render(model.renderButtonsRow())

	rows = append(rows, buttons)

	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// renderHeader draws the screen title, separator, and subtitle.
func (model *Model) renderHeader() string {
	headerTitle := model.style.header.Render(headerTitle)
	headerSeparator := model.style.headerSeparator.Render(headerSeparator)
	headerSubtitle := model.style.headerSubtitle.Render(headerSubtitle)

	return headerTitle + headerSeparator + headerSubtitle
}

// reviewValueWidth returns the shared width of every diff value, clamped to the space left of the marker.
func (model *Model) reviewValueWidth(innerWidth int) int {
	columnWidth := max(innerWidth-labelColumnWidth-fieldValueLeftPadding, 1)
	availableValueWidth := max(columnWidth-reviewDiffOverheadWidth(), 0)

	longestValueWidth := 0
	for _, diff := range model.diffs {
		longestValueWidth = max(longestValueWidth, lipgloss.Width(reviewOldValue(diff)))
		longestValueWidth = max(longestValueWidth, lipgloss.Width(diff.field.NewValue))
	}

	return min(longestValueWidth, availableValueWidth)
}

// reviewDiffOverheadWidth returns the prefix and acceptance marker columns around a diff value.
func reviewDiffOverheadWidth() int {
	prefixWidth := max(lipgloss.Width(diffRemovedPrefix), lipgloss.Width(diffAddedPrefix))
	markerWidth := max(lipgloss.Width(" "+diffAcceptedMarker), lipgloss.Width(" "+diffRejectedMarker))

	return prefixWidth + markerWidth
}

// renderReviewCard wraps the changed rows of one card in a bordered box. It returns an empty string when the card has no changed rows.
func (model *Model) renderReviewCard(title string, card metatagfields.Card, contentWidth int, valueWidth int) string {
	innerWidth := max(contentWidth-borderWidth, 0)
	diffLines := make([]string, 0, len(model.diffs)*2)
	for _, diff := range model.diffs {
		if diff.field.Card != card {
			continue
		}

		diffLines = append(diffLines, model.renderReviewDiffLines(diff, innerWidth, valueWidth)...)
	}
	if len(diffLines) == 0 {
		return ""
	}

	lines := make([]string, 0, len(diffLines)+1)
	lines = append(lines, model.style.cardTitle.Render(title))
	lines = append(lines, diffLines...)

	return model.style.card.Width(contentWidth).Render(strings.Join(lines, "\n"))
}

// renderReviewDiffLines draws the removed and added lines of one changed field.
func (model *Model) renderReviewDiffLines(diff diffField, innerWidth int, valueWidth int) []string {
	columnWidth := max(innerWidth-labelColumnWidth-fieldValueLeftPadding, 1)

	labelStyle := model.style.rowLabel
	if diff.field.Key == model.focusedField {
		labelStyle = model.style.rowLabelFocused
	}

	marker := diffRejectedMarker
	if diff.accepted {
		marker = diffAcceptedMarker
	}
	addedStyle := model.style.diffAdded
	if diff.field.Key == model.focusedField {
		addedStyle = model.style.diffAddedFocused
	}

	markerSuffix := " " + marker
	markerWidth := lipgloss.Width(markerSuffix)
	oldValue := padDisplayRight(ansi.Truncate(reviewOldValue(diff), valueWidth, "..."), valueWidth)
	newValue := padDisplayRight(ansi.Truncate(diff.field.NewValue, valueWidth, "..."), valueWidth)

	// Reserve the marker column on the removed line so both prefixes stay aligned under right alignment.
	oldText := diffRemovedPrefix + oldValue + strings.Repeat(" ", markerWidth)
	newText := diffAddedPrefix + newValue + markerSuffix

	oldLine := model.style.diffRemoved.Width(columnWidth).Align(lipgloss.Right).Render(oldText)
	newLine := addedStyle.Width(columnWidth).Align(lipgloss.Right).Render(newText)

	return []string{
		lipgloss.JoinHorizontal(
			lipgloss.Top,
			labelStyle.Width(labelColumnWidth).Render(diff.field.Label),
			strings.Repeat(" ", fieldValueLeftPadding),
			oldLine,
		),
		lipgloss.JoinHorizontal(
			lipgloss.Top,
			strings.Repeat(" ", labelColumnWidth+fieldValueLeftPadding),
			newLine,
		),
	}
}

// renderButtonsRow draws the action buttons.
func (model *Model) renderButtonsRow() string {
	visibleButtons := model.visibleButtons()
	focusedPosition := model.focusedButtonPosition()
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

// reviewOldValue returns the current display value of a diff field.
func reviewOldValue(diff diffField) string {
	if diff.field.OldValue == "" {
		return emptyValueText
	}

	return diff.field.OldValue
}

// padDisplayRight pads value with spaces to width when its display width is smaller.
func padDisplayRight(value string, width int) string {
	if padding := width - lipgloss.Width(value); padding > 0 {
		return value + strings.Repeat(" ", padding)
	}

	return value
}
