package whichkey

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"

	"wired/internal/app/action"
)

// Render returns the whichkey card.
//
// the mapped actions are sorted by key rank and then alphabetically, packed into left-to-right columns, and the card
// grows with the number of rows up to maxCardHeight (half the window).
func (model *Model) Render(windowWidth int, windowHeight int) string {
	actions := model.mappedActions()
	sortActions(actions)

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

// actionEntry is a single action mapped from the keymap, its key, and its rendered text width.
type actionEntry struct {
	key   string
	text  string
	width int
}

// mappedActions compiles every active binding into an actionEntry.
func (model *Model) mappedActions() []actionEntry {
	entries := make([]actionEntry, 0, len(model.bindings))
	for _, binding := range model.bindings {
		help := binding.Keys.Help()
		entries = append(entries, model.actionEntry(help.Key, model.annotateDescription(help.Desc, binding.Action)))
	}

	return entries
}

// actionEntry renders one "{key} -> {description}" line together with its width.
func (model *Model) actionEntry(key string, description string) actionEntry {
	text := model.renderEntry(key, description)
	return actionEntry{key: key, text: text, width: lipgloss.Width(text)}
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

// layoutRows splits the sorted entries into columns. The widest entry's width decides the column count over the window,
// and every column's width is the widest entry within it. Entries fill column by column, top to bottom, left to right.
func (model *Model) layoutRows(actions []actionEntry, windowWidth int, windowHeight int) []string {
	maxCardHeight := windowHeight / 2
	usableRowCount := maxCardHeight - cardTopPadding - hintGapHeight - 1 // this 1 is the hint line

	var widest int
	for _, entry := range actions {
		widest = max(widest, entry.width)
	}

	// column count from width: how many times the widest entry fits horizontally.
	columnCount := max((windowWidth+columnGap)/(widest+columnGap), 1)
	if columnCount > len(actions) {
		columnCount = len(actions)
	}

	usableRowCount = min(usableRowCount, (len(actions)+columnCount-1)/columnCount)
	usableRowCount = max(usableRowCount, 1)
	columnCount = (len(actions) + usableRowCount - 1) / usableRowCount

	columns := make([][]string, columnCount)
	columnWidths := make([]int, columnCount)
	for index, entry := range actions {
		column := index / usableRowCount
		columns[column] = append(columns[column], entry.text)
		columnWidths[column] = max(columnWidths[column], entry.width)
	}

	var rows []string
	for rowIndex := range usableRowCount {
		var row []string
		for columnIndex, column := range columns {
			if rowIndex < len(column) {
				// Cells pad to their own column's width so every column aligns.
				row = append(
					row,
					column[rowIndex]+strings.Repeat(" ", columnWidths[columnIndex]-lipgloss.Width(column[rowIndex])),
				)
			}
		}

		if len(row) == 0 {
			break
		}

		rows = append(rows, strings.TrimRight(strings.Join(row, strings.Repeat(" ", columnGap)), " "))
	}

	return rows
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

// annotateDescription prefixes the description with the action's glyph when one exists.
func (model *Model) annotateDescription(description string, element action.Action) string {
	glyph, ok := actionGlyph(element)
	if !ok {
		return description
	}

	return glyph + " " + description
}

// sortActions orders the entries by key rank and then alphabetically.
func sortActions(actions []actionEntry) {
	slices.SortFunc(actions, func(first actionEntry, second actionEntry) int {
		rank := cmp.Compare(keyRank([]rune(first.key)), keyRank([]rune(second.key)))
		if rank != 0 {
			return rank
		}

		return strings.Compare(strings.ToLower(first.key), strings.ToLower(second.key))
	})
}

// keyRank labels a key based on the rendering order.
func keyRank(runes []rune) int {
	if len(runes) != 1 {
		return keyRankLast
	}

	character := runes[0]
	switch {
	case unicode.IsLower(character):
		return keyRankLower
	case unicode.IsUpper(character):
		return keyRankUpper
	case unicode.IsDigit(character):
		return keyRankDigit
	default:
		return keyRankLast
	}
}
