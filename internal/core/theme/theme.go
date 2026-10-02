// Package theme loads the color palette shared across all UI components.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"

	"wired/internal/core/config"
)

type Theme struct {
	Surface                color.Color
	SurfaceAlt             color.Color
	BorderPanel            color.Color
	Track                  color.Color
	TextFaint              color.Color
	TextMuted              color.Color
	TextDim                color.Color
	TextPrimary            color.Color
	TextStrong             color.Color
	AccentDeep             color.Color
	AccentInteractive      color.Color
	AccentInteractiveLight color.Color
	AccentPrompt           color.Color
	AccentBright           color.Color
	AccentError            color.Color
	AccentDanger           color.Color
}

// New initializes all of the theme's colors by mapping each hex string to a lipgloss color.
func New(configTheme config.ThemeConfig) Theme {
	return Theme{
		Surface:                lipgloss.Color(configTheme.Surface),
		SurfaceAlt:             lipgloss.Color(configTheme.SurfaceAlt),
		BorderPanel:            lipgloss.Color(configTheme.BorderPanel),
		Track:                  lipgloss.Color(configTheme.Track),
		TextFaint:              lipgloss.Color(configTheme.TextFaint),
		TextMuted:              lipgloss.Color(configTheme.TextMuted),
		TextDim:                lipgloss.Color(configTheme.TextDim),
		TextPrimary:            lipgloss.Color(configTheme.TextPrimary),
		TextStrong:             lipgloss.Color(configTheme.TextStrong),
		AccentDeep:             lipgloss.Color(configTheme.AccentDeep),
		AccentInteractive:      lipgloss.Color(configTheme.AccentInteractive),
		AccentInteractiveLight: lipgloss.Color(configTheme.AccentInteractiveLight),
		AccentPrompt:           lipgloss.Color(configTheme.AccentPrompt),
		AccentBright:           lipgloss.Color(configTheme.AccentBright),
		AccentError:            lipgloss.Color(configTheme.AccentError),
		AccentDanger:           lipgloss.Color(configTheme.AccentDanger),
	}
}

// Default returns the theme built from config.Defaults.
func Default() Theme {
	return New(config.Defaults().Theme)
}
