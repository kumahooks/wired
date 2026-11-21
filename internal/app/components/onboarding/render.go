package onboarding

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Render draws the current onboarding page, clamped to the window bounds.
func (model *Model) Render(windowWidth int, windowHeight int) string {
	windowWidth = max(windowWidth, 0)
	windowHeight = max(windowHeight, 0)

	contentWidth := min(cardWidth, max(windowWidth-frameOverhead, 0))
	button := model.style.button.Render(buttonLabel)

	// the card degrades to the size message when the content area cannot fit the button.
	if contentWidth < lipgloss.Width(button) {
		wrappedMessage := ansi.Wordwrap(smallWindowText, contentWidth, " ")
		content := model.style.muted.Width(contentWidth).Align(lipgloss.Center).Render(wrappedMessage)
		card := model.style.frame.Render(content)

		return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(card)
	}

	currentPage := model.currentPage()

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		model.renderHeader(contentWidth),
		"",
		model.renderBody(currentPage, contentWidth, windowHeight),
		"",
		button,
		"",
		model.renderHint(contentWidth),
	)

	card := model.style.frame.Render(content)
	return lipgloss.NewStyle().MaxWidth(windowWidth).MaxHeight(windowHeight).Render(card)
}

// renderHeader draws the card title, separator, and subtitle.
func (model *Model) renderHeader(contentWidth int) string {
	header := model.style.header.Render(headerTitle) +
		model.style.headerSeparator.Render(headerSeparator) +
		model.style.headerSubtitle.Render(headerSubtitle)

	return ansi.Truncate(header, contentWidth, "...")
}

// renderSectionHeading draws the current page's title with its subtitle on the next line.
func (model *Model) renderSectionHeading(page page) string {
	return model.style.sectionTitle.Render(page.title) + "\n" + model.style.sectionSubtitle.Render(page.subtitle)
}

// renderBody draws the page heading and prose into the fixed body height.
func (model *Model) renderBody(page page, contentWidth int, windowHeight int) string {
	visibleHeight := min(bodyHeight, max(windowHeight-bodyVerticalChrome, 1))

	content := model.renderSectionHeading(page) + "\n\n" + model.renderProse(page.body)
	body := lipgloss.NewStyle().Width(contentWidth).Render(content)
	lines := strings.Split(body, "\n")
	if len(lines) > visibleHeight {
		lines = append(lines[:visibleHeight-1], model.style.muted.Render("..."))
	}

	return lipgloss.NewStyle().Width(contentWidth).Height(visibleHeight).Render(strings.Join(lines, "\n"))
}

// renderHint draws the page navigation hint with the page counter on the right.
func (model *Model) renderHint(contentWidth int) string {
	hint := strings.Join(
		[]string{
			model.style.key.Render(model.keyMap.MoveLeft.Help().Key) + "/" +
				model.style.key.Render(model.keyMap.MoveRight.Help().Key) +
				model.style.hint.Render(" to change pages"),
			model.style.key.Render(model.keyMap.GoBack.Help().Key) +
				model.style.hint.Render(" to close"),
			model.style.key.Render(model.keyMap.Select.Help().Key) +
				model.style.hint.Render(" to select"),
		},
		model.style.hint.Render(hintSeparator),
	)

	position, total := model.clampedPageIndex()+1, len(onboardingPages)
	counter := model.style.pageCount.Render(fmt.Sprintf("%d/%d", position, total))
	leftWidth := max(contentWidth-lipgloss.Width(counter)-hintGapWidth, 0)

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		lipgloss.NewStyle().Width(leftWidth).Render(ansi.Truncate(hint, leftWidth, "...")),
		strings.Repeat(" ", hintGapWidth),
		counter,
	)
}
