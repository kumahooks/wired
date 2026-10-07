package footer

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the footer bar. The mode, volume, and app name items keep their cells pinned to the corners, and the track
// title takes the width left between them inside the padded content area.
func (model *Model) Render(windowWidth int) string {
	modeText := model.renderMode()
	modeTextLength := lipgloss.Width(modeText)

	separatorText := model.renderLeftSeparator()
	separatorTextLength := lipgloss.Width(separatorText)

	rightSeparatorText := model.renderRightSeparator()
	rightSeparatorTextLength := lipgloss.Width(rightSeparatorText)

	volumeText := model.renderVolume()
	volumeTextLength := lipgloss.Width(volumeText)

	appNameText := model.renderAppName()
	appNameTextLength := lipgloss.Width(appNameText)

	fixedLength := modeTextLength + separatorTextLength + volumeTextLength + rightSeparatorTextLength + appNameTextLength
	trackWidth := max(windowWidth-2*horizontalPadding-fixedLength, 0)

	trackText := ansi.Truncate(model.renderTrack(), trackWidth, "...")
	trackTextLength := lipgloss.Width(trackText)

	fillerText := strings.Repeat(" ", max(trackWidth-trackTextLength, 0))

	content := lipgloss.JoinHorizontal(
		lipgloss.Left,
		modeText,
		separatorText,
		trackText,
		fillerText,
		volumeText,
		rightSeparatorText,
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

// renderLeftSeparator renders the diagonal separator between the mode and the track text.
func (model *Model) renderLeftSeparator() string {
	if model.trackText == "" {
		return ""
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		model.style.separatorLeft.Render(separatorLeft),
		model.style.separatorRight.Render(separatorRight),
	)
}

// renderRightSeparator renders the diagonal separator between the volume and the app name.
func (model *Model) renderRightSeparator() string {
	if model.appNameText == "" {
		return ""
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		model.style.rightSeparatorLeft.Render(separatorLeft),
		model.style.rightSeparatorRight.Render(separatorRight),
	)
}

// renderTrack renders the track text.
func (model *Model) renderTrack() string {
	return model.style.track.Render(model.trackText)
}

// renderVolume renders the volume text in the left of the right corner.
func (model *Model) renderVolume() string {
	return model.style.volume.Render(model.volumeText)
}

// Height is the bar's height.
func (model *Model) Height() int {
	return height
}

// renderAppName renders the right corner app text.
func (model *Model) renderAppName() string {
	if model.appNameText == "" {
		return ""
	}

	return model.style.appName.Render(model.appNameText)
}
