package whichkey

import (
	"wired/internal/app/action"
)

// actionGlyph returns the rendering glyph shown before the given action's description in the whichkey card.
func actionGlyph(element action.Action) (string, bool) {
	switch element := element.(type) {
	case action.ReloadConfigAction:
		return "󰑓", true
	case action.OpenLibraryStatsAction:
		return "󱖫", true
	case action.OpenLastfmAction:
		return "󰒿", true
	case action.EnqueueAction:
		if element.ClearBefore {
			return "󰝛", true
		}

		return "󰷞", true
	case action.PopTrackAction:
		return "", true
	case action.ToggleRepeatModeAction:
		return "󰑖", true
	case action.TogglePlayModeAction:
		return "", true
	case action.ClearPlaylistAction:
		return "🗑", true
	case action.ToggleVolumeMuteAction:
		return "", true
	default:
		return "", false
	}
}
