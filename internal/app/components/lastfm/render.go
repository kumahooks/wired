package lastfm

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"wired/internal/core/measure"
)

// Render draws the last.fm overlay card.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	windowWidth = max(windowWidth, 0)
	windowHeight = max(windowHeight, 0)

	naturalWidth := max(authCardWidth, lipgloss.Width(model.renderHeader()))
	contentWidth := min(naturalWidth, max(windowWidth-frameOverhead, 0))
	contentHeight := max(windowHeight-frameVerticalOverhead, 0)

	content := model.renderContent(contentWidth, contentHeight)
	if !measure.Fits(content, contentWidth, contentHeight) {
		content = model.renderSmallWindow(contentWidth)
	}

	card := model.style.frame.Width(contentWidth + frameOverhead).Render(content)
	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(card)
}

// renderContent composes the header, the account grid, and the auth status block when there is room for it.
func (model *Model) renderContent(windowWidth int, windowHeight int) string {
	header := model.renderHeader()
	grid := model.renderGrid()
	clippedHeader := lipgloss.NewStyle().MaxWidth(windowWidth).Render(header)

	rows := []string{clippedHeader, grid}

	if lipgloss.Height(clippedHeader)+lipgloss.Height(grid)+authStatusHeight <= windowHeight {
		rows = append(rows, model.renderAuthStatusLines(windowWidth))
	}

	return lipgloss.JoinVertical(lipgloss.Center, rows...)
}

// renderSmallWindow draws the fallback message for a window that cannot fit the grid.
func (model *Model) renderSmallWindow(windowWidth int) string {
	wrappedMessage := ansi.Wordwrap(smallWindowText, max(windowWidth, 0), " ")
	return model.style.muted.Width(max(windowWidth, 0)).Align(lipgloss.Center).Render(wrappedMessage)
}

// renderHeader draws the screen title, separator, and subtitle.
func (model *Model) renderHeader() string {
	headerTitle := model.style.header.Render(headerTitle)
	headerSeparator := model.style.headerSeparator.Render(headerSeparator)
	headerSubtitle := model.style.headerSubtitle.Render(headerSubtitle)

	return headerTitle + headerSeparator + headerSubtitle
}

// renderGrid draws the account card and the action buttons row.
func (model *Model) renderGrid() string {
	return lipgloss.JoinVertical(lipgloss.Center, model.renderAccountCard(), model.renderButtonsRow())
}

// renderAccountCard draws the account card, holding the authenticated account's username.
func (model *Model) renderAccountCard() string {
	usernameValue := model.style.empty.Render(usernameEmptyValue)
	if model.scrobbleClient.IsAuthenticated() && model.scrobbleClient.Username() != "" {
		usernameValue = model.style.rowValue.Render(model.scrobbleClient.Username())
	}

	row := lipgloss.JoinHorizontal(
		lipgloss.Top,
		model.style.rowLabel.Render(usernameLabel),
		" ",
		usernameValue,
	)

	return model.style.card.Width(authCardWidth).Render(row)
}

// renderButtonsRow draws the action buttons visible for the current auth state.
func (model *Model) renderButtonsRow() string {
	visibleButtons := model.visibleButtons()
	focusedPosition := model.clampedCursorPosition()
	buttonsRendering := make([]string, 0, len(visibleButtons)*2)

	for position, visibleButton := range visibleButtons {
		if position > 0 {
			buttonsRendering = append(buttonsRendering, buttonSpacing)
		}

		if position == focusedPosition {
			buttonsRendering = append(
				buttonsRendering,
				model.style.buttonFocused.Render(visibleButton.label),
			)
		} else {
			buttonsRendering = append(
				buttonsRendering,
				model.style.buttonBlurred.Render(visibleButton.label),
			)
		}
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, buttonsRendering...)
}

// renderAuthStatusLines draws the auth status block below the grid.
func (model *Model) renderAuthStatusLines(windowWidth int) string {
	lines := make([]string, authStatusHeight)

	if model.scrobbleClient.IsAuthenticating() {
		lines[1] = fmt.Sprintf("%s %s", authenticatingStatusText, model.spinner.View())
	}

	centeredStyle := model.style.muted.Width(windowWidth).Align(lipgloss.Center)
	renderedLines := make([]string, 0, len(lines))
	for _, line := range lines {
		renderedLines = append(renderedLines, centeredStyle.Render(line))
	}

	return strings.Join(renderedLines, "\n")
}
