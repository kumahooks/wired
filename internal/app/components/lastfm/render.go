package lastfm

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the last.fm overlay card.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	windowWidth = max(windowWidth, 0)
	windowHeight = max(windowHeight, 0)

	naturalWidth := max(authCardWidth, lipgloss.Width(model.renderHeader()))
	contentWidth := min(naturalWidth, max(windowWidth-frameOverhead, 0))
	contentHeight := max(windowHeight-frameVerticalOverhead, 0)

	header := lipgloss.NewStyle().MaxWidth(contentWidth).Render(model.renderHeader())

	gridHeight := contentHeight - headerHeight
	rows := []string{header, model.renderGrid(contentWidth, gridHeight)}
	if contentHeight >= headerHeight+compactGridBodyHeight+authStatusHeight {
		gridHeight -= authStatusHeight

		rows[1] = model.renderGrid(contentWidth, gridHeight)
		rows = append(rows, model.renderAuthStatusLines(contentWidth))
	}

	content := lipgloss.JoinVertical(lipgloss.Center, rows...)

	card := model.style.frame.Width(contentWidth + frameOverhead).Render(content)
	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(card)
}

// renderHeader draws the screen title, separator, and subtitle.
func (model *Model) renderHeader() string {
	headerTitle := model.style.header.Render(headerTitle)
	headerSeparator := model.style.headerSeparator.Render(headerSeparator)
	headerSubtitle := model.style.headerSubtitle.Render(headerSubtitle)

	return headerTitle + headerSeparator + headerSubtitle
}

func (model *Model) renderGrid(windowWidth int, windowHeight int) string {
	if windowWidth < compactGridBodyWidth || windowHeight < compactGridBodyHeight {
		wrappedMessage := ansi.Wordwrap(smallWindowText, max(windowWidth, 0), " ")
		return model.style.muted.Width(max(windowWidth, 0)).Align(lipgloss.Center).Render(wrappedMessage)
	}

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
