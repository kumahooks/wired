package progressbar

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the progress bar. The elapsed time is pinned to the left and the total duration to the right, while the
// bar takes the width left between them.
func (model *Model) Render(windowWidth int) string {
	elapsedText := model.renderElapsed()
	elapsedTextLength := lipgloss.Width(elapsedText)

	totalText := model.renderTotal()
	totalTextLength := lipgloss.Width(totalText)

	barWidth := windowWidth - 2*horizontalPadding - elapsedTextLength - totalTextLength - 2*itemGap
	if barWidth <= 0 {
		content := ansi.Truncate(elapsedText+" "+totalText, max(windowWidth-2*horizontalPadding, 0), "")

		return lipgloss.NewStyle().
			MaxWidth(windowWidth).
			PaddingLeft(horizontalPadding).
			PaddingRight(horizontalPadding).
			Render(content)
	}

	barText := model.renderBar(barWidth)

	content := lipgloss.JoinHorizontal(
		lipgloss.Left,
		elapsedText,
		strings.Repeat(" ", itemGap),
		barText,
		strings.Repeat(" ", itemGap),
		totalText,
	)

	return lipgloss.NewStyle().
		MaxWidth(windowWidth).
		PaddingLeft(horizontalPadding).
		PaddingRight(horizontalPadding).
		Render(content)
}

// renderElapsed renders the elapsed time text.
func (model *Model) renderElapsed() string {
	return model.style.elapsed.Render(formatPlaybackTime(model.elapsed))
}

// renderTotal renders the total duration text.
func (model *Model) renderTotal() string {
	if model.total <= 0 {
		return model.style.total.Render(unknownDurationText)
	}

	return model.style.total.Render(formatPlaybackTime(model.total))
}

// renderBar draws the bar's played portion, playhead, and empty remainder across the given width.
func (model *Model) renderBar(barWidth int) string {
	if model.total <= 0 {
		return model.style.barEmpty.Render(strings.Repeat(barEmptyGlyph, barWidth))
	}

	progress := float64(model.elapsed) / float64(model.total)
	progress = max(0, min(1, progress))

	filled := min(int(progress*float64(barWidth)), barWidth)
	if filled >= barWidth {
		return model.style.barFill.Render(strings.Repeat(barFillGlyph, barWidth))
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		model.style.barFill.Render(strings.Repeat(barFillGlyph, filled)),
		model.style.barHead.Render(barHeadGlyph),
		model.style.barEmpty.Render(strings.Repeat(barEmptyGlyph, barWidth-filled-1)),
	)
}
