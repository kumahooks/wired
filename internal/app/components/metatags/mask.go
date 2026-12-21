package metatags

import (
	tea "charm.land/bubbletea/v2"

	"wired/internal/core/metatagfields"
)

// filterMaskMessage drops the characters a message would type that the mask does not take.
func filterMaskMessage(mask metatagfields.Mask, message tea.Msg) tea.Msg {
	switch message := message.(type) {
	case tea.KeyPressMsg:
		if message.Text == "" || mask.AcceptsText(message.Text) {
			return message
		}

		return nil
	case tea.PasteMsg:
		pastedText := mask.Apply(message.Content)
		if pastedText == "" {
			return nil
		}

		return tea.PasteMsg{Content: pastedText}
	default:
		return message
	}
}
