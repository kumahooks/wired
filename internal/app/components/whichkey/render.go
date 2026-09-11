package whichkey

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
)

// Render returns the whichkey card.
//
// the mapped actions are sorted by rendered width in ascending order, packed into rows, and the card grows with the number
// of rows up to maxCardHeight (half the window).
func (model *Model) Render(windowWidth int, windowHeight int) string {
	actions := model.mappedActions()
	slices.SortFunc(actions, func(first actionEntry, second actionEntry) int {
		return first.width - second.width
	})

	rows := model.layoutRows(actions, windowWidth, windowHeight)

	lines := slices.Clone(rows)
	for range hintGapHeight {
		lines = append(lines, "")
	}
	lines = append(
		lines,
		model.style.hint.Width(windowWidth).AlignHorizontal(lipgloss.Center).Render(model.renderHint()),
	)

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)

	return model.style.card.
		Width(windowWidth).
		MaxWidth(windowWidth).
		Height(model.cardHeight(len(rows))).
		Render(content)
}

// cardHeight is the card's rendered height for a given number of action rows.
func (model *Model) cardHeight(rowCount int) int {
	return cardTopPadding + rowCount + hintGapHeight + 1
}

// actionEntry is a single action mapped from the keymap and its rendered text width.
type actionEntry struct {
	text  string
	width int
}

// mappedActions compiles every active binding into an actionEntry.
func (model *Model) mappedActions() []actionEntry {
	entries := make([]actionEntry, 0, len(model.bindings))
	for _, binding := range model.bindings {
		help := binding.Keys.Help()
		entries = append(entries, model.actionEntry(help.Key, help.Desc))
	}

	return entries
}

// actionEntry renders one "{key} -> {description}" line together with its width.
func (model *Model) actionEntry(key string, description string) actionEntry {
	text := model.renderEntry(key, description)
	return actionEntry{text: text, width: lipgloss.Width(text)}
}

// layoutRows renders the mapped action entries as rows.
func (model *Model) layoutRows(actions []actionEntry, windowWidth int, windowHeight int) []string {
	maxCardHeight := windowHeight / 2
	usableRowCount := maxCardHeight - cardTopPadding - hintGapHeight - 1 // this 1 is the hint line

	var rows []string
	var currentRow []string
	currentRowWidth := 0

	flushRow := func() {
		rows = append(rows, strings.Join(currentRow, strings.Repeat(" ", columnGap)))
		currentRow = nil
		currentRowWidth = 0
	}

	for _, act := range actions {
		entryWidth := act.width
		if currentRowWidth > 0 {
			entryWidth += columnGap
		}

		if currentRowWidth+entryWidth > windowWidth && len(currentRow) > 0 {
			flushRow()
			entryWidth = act.width
		}

		currentRow = append(currentRow, act.text)
		currentRowWidth += entryWidth
	}

	if len(currentRow) > 0 {
		flushRow()
	}

	if len(rows) > usableRowCount {
		rows = rows[:max(usableRowCount, 0)]
		panic("TODO: whichkey action rendering pagination Q_Q")
	}

	return rows
}

// renderEntry formats a single command line in the "{key} -> {description}" form.
func (model *Model) renderEntry(key string, description string) string {
	parts := []string{
		model.style.key.Render(key),
		model.style.separator.Render("->"),
		model.style.description.Render(description),
	}

	return strings.Join(parts, " ")
}

// renderHint builds the close hint shown on the card's last line.
func (model *Model) renderHint() string {
	parts := []string{
		model.style.key.Render(model.closeKey),
		model.style.separator.Render("·"),
		model.style.description.Render("close"),
	}

	return strings.Join(parts, " ")
}
