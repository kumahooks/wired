package initializing

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"wired/internal/core/logging"
)

// Render returns the full-screen init view with the card (log area and buttons) centered in it.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	if windowWidth < minWindowWidth || windowHeight < minWindowHeight {
		wrappedMessage := ansi.Wordwrap(smallWindowText, max(windowWidth, 0), " ")
		return model.style.hint.Width(windowWidth).Align(lipgloss.Center).Render(wrappedMessage)
	}

	card := model.buildCard()

	return lipgloss.Place(windowWidth, windowHeight, lipgloss.Center, lipgloss.Center, card)
}

// buildCard assembles the initialization card, rendering title, log area, button row, and the hint.
func (model *Model) buildCard() string {
	sections := []string{
		model.style.header.Render("wire(d) is starting..."),
		model.renderLogArea(),
		model.renderButtonRow(),
		model.style.hint.Render(model.renderHint()),
	}

	content := strings.Join(sections, "\n\n")
	return model.style.card.Render(content)
}

// renderLogArea builds a fixed-height log area of maxVisibleLogLines lines.
func (model *Model) renderLogArea() string {
	rows := model.visibleLogRows(model.visibleLogs())
	body := strings.Join(rows, "\n")

	for lipgloss.Height(body) < maxVisibleLogLines {
		rows = append(rows, model.style.logInfo.Render(""))
		body = strings.Join(rows, "\n")
	}

	return model.style.logArea.Width(logAreaWidth).Height(maxVisibleLogLines).Render(body)
}

// visibleLogs returns the logs that fit in the fixed log area.
func (model *Model) visibleLogs() []logging.Log {
	if model.followTail {
		return model.logger.Tail(maxVisibleLogLines)
	}

	return model.logger.LogsFrom(model.logAnchor, maxVisibleLogLines)
}

// visibleLogRows returns the rendered log lines that fit in the fixed log area (at most maxVisibleLogLines).
func (model *Model) visibleLogRows(entries []logging.Log) []string {
	logRows := make([]string, 0, len(entries))

	for _, log := range entries {
		logRows = append(logRows, model.renderLog(log))
	}

	return logRows
}

// renderLog styles one log according to its level.
func (model *Model) renderLog(log logging.Log) string {
	line := ansi.Truncate(formatLog(log), logAreaContentWidth, "…")

	switch log.Level {
	case logging.LevelDebug:
		return model.style.logDebug.Render(line)
	case logging.LevelWarning:
		return model.style.logWarning.Render(line)
	default:
		return model.style.logInfo.Render(line)
	}
}

// formatLog renders a log with the shared log prefix.
func formatLog(log logging.Log) string {
	message := strings.ReplaceAll(log.Message, "\r\n", " ")
	message = strings.ReplaceAll(message, "\n", " ")
	message = strings.ReplaceAll(message, "\r", " ")

	return fmt.Sprintf("(%s) [%s] - %s", log.Timestamp.Format("02/01 15:04:05.000"), log.Level, message)
}

// renderButtonRow renders the buttons visible in the current mode horizontally with spacing between them.
func (model *Model) renderButtonRow() string {
	visibleButtons := model.visibleButtons()
	focusedPosition := model.clampedCursorPosition()
	buttonsRendering := make([]string, 0, len(visibleButtons)*2)

	for position, visibleButton := range visibleButtons {
		// Between every button there's a spacer.
		if position > 0 {
			buttonsRendering = append(buttonsRendering, buttonSpacing)
		}

		// Buttons are styled dynamically based on whether they are currently selected by the cursor or not.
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

	return lipgloss.JoinHorizontal(lipgloss.Center, buttonsRendering...)
}

// renderHint builds a hint line from the keymap bindings, separated by hintSeparator. There are only four actions the
// user can do in this UI state. The move left/right actions are joined together for styling purposes.
func (model *Model) renderHint() string {
	moveLeftKey := model.keyMap.MoveLeft.Help().Key
	moveRightKey := model.keyMap.MoveRight.Help().Key
	selectKey := model.keyMap.Select.Help().Key
	quitKey := model.keyMap.Quit.Help().Key

	parts := []string{
		moveLeftKey + "/" + moveRightKey + " to move",
		selectKey + " to select",
		quitKey + " to quit",
	}

	return strings.Join(parts, hintSeparator)
}
