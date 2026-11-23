package whichkey

import (
	"wired/internal/app/action"
)

// actionGlyph returns the rendering glyph shown before the given action's description in the whichkey card.
func actionGlyph(element action.Action, useNerdFont bool) (string, bool) {
	switch element := element.(type) {
	case action.ReloadConfigAction:
		return pickGlyph(useNerdFont, "󰑓", "R"), true
	case action.OpenLibraryStatsAction:
		return pickGlyph(useNerdFont, "󱖫", "S"), true
	case action.OpenLastfmAction:
		return pickGlyph(useNerdFont, "󰒿", "L"), true
	case action.OpenFileMetatagsAction:
		return pickGlyph(useNerdFont, "", "V"), true
	case action.EnqueueAction:
		if element.ClearBefore {
			return pickGlyph(useNerdFont, "󰝛", "++"), true
		}

		return pickGlyph(useNerdFont, "󰷞", "+"), true
	case action.PopTrackAction:
		return pickGlyph(useNerdFont, "", "x"), true
	case action.ToggleRepeatModeAction:
		return pickGlyph(useNerdFont, "󰑖", "r"), true
	case action.TogglePlayModeAction:
		return pickGlyph(useNerdFont, "", "m"), true
	case action.ClearPlaylistAction:
		return pickGlyph(useNerdFont, "\uea81", "X"), true
	case action.ToggleVolumeMuteAction:
		return pickGlyph(useNerdFont, "", "v"), true
	default:
		return "", false
	}
}

// pickGlyph returns the Nerd Font glyph when enabled, or the ASCII fallback otherwise.
func pickGlyph(useNerdFont bool, nerdGlyph string, asciiGlyph string) string {
	if useNerdFont {
		return nerdGlyph
	}

	return asciiGlyph
}
