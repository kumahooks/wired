package footer

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Render draws the footer bar.
func (model *Model) Render(windowWidth int) string {
	modeText := model.renderMode()
	modeTextLength := lipgloss.Width(modeText)

	middleText := model.renderMiddle()
	middleTextLength := lipgloss.Width(middleText)

	separatorText := model.renderSeparator()
	separatorTextLength := lipgloss.Width(separatorText)

	appNameText := model.renderAppName()
	appNameTextLength := lipgloss.Width(appNameText)

	fillerLength := max(
		windowWidth-2*horizontalPadding-modeTextLength-separatorTextLength-middleTextLength-appNameTextLength,
		0,
	)
	fillerText := strings.Repeat(" ", fillerLength)

	content := lipgloss.JoinHorizontal(
		lipgloss.Left,
		modeText,
		separatorText,
		middleText,
		fillerText,
		appNameText,
	)

	return lipgloss.NewStyle().
		MaxWidth(windowWidth).
		PaddingLeft(horizontalPadding).
		PaddingRight(horizontalPadding).
		Render(content)
}

// renderMode renders the left corner mode text.
func (model *Model) renderMode() string {
	return model.style.mode.Render(model.mode.modeText())
}

// renderSeparator renders the diagonal separator.
func (model *Model) renderSeparator() string {
	if model.middleText == "" {
		return ""
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		model.style.separatorLeft.Render(separatorLeft),
		model.style.separatorRight.Render(separatorRight),
	)
}

// renderMiddle renders the middle text.
func (model *Model) renderMiddle() string {
	return model.style.middle.Render(model.middleText)
}

// renderAppName renders the right corner app text.
func (model *Model) renderAppName() string {
	if model.appNameText == "" {
		return ""
	}

	return model.style.appName.Render(model.appNameText)
}

// Height is the bar's height.
func (model *Model) Height() int {
	return height
}
