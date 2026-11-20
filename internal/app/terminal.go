package ui

import (
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"wired/internal/core/terminal"
)

// terminalFeaturesQueryCommand returns a tea.Cmd that asks the terminal for its rendering features.
func terminalFeaturesQueryCommand() tea.Cmd {
	return tea.Raw(terminal.QuerySequence())
}

// foldTerminalFeatures folds a tea message into the tracked terminal features and reports whether the message can change
// the cover support.
func foldTerminalFeatures(terminalFeatures *terminal.Features, message tea.Msg) bool {
	switch message := message.(type) {
	case uv.KittyGraphicsEvent:
		if string(message.Payload) == "OK" {
			terminalFeatures.SetKittyGraphicsSupport()
		}
	case uv.PixelSizeEvent:
		terminalFeatures.SetPixelSize(message.Width, message.Height)
	case uv.CellSizeEvent:
		terminalFeatures.SetCellSize(message.Width, message.Height)
	case tea.WindowSizeMsg:
		terminalFeatures.SetCellDimensions(message.Width, message.Height)
	default:
		return false
	}

	return true
}
