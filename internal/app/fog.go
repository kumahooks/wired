package ui

import (
	"image/color"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// fadeToward fades fromColor toward toColor by factor in [0, 1], keeping the result opaque.
func fadeToward(fromColor color.Color, toColor color.Color, factor float64) color.Color {
	if fromColor == nil || toColor == nil {
		return fromColor
	}

	fromRed, fromGreen, fromBlue, _ := fromColor.RGBA()
	toRed, toGreen, toBlue, _ := toColor.RGBA()

	return color.RGBA{
		R: fadeChannel(fromRed, toRed, factor),
		G: fadeChannel(fromGreen, toGreen, factor),
		B: fadeChannel(fromBlue, toBlue, factor),
		A: 0xff,
	}
}

// fadeChannel fades a single 16-bit color channel fromChannel toward to by factor in [0, 1], clamped into the 8-bit range.
func fadeChannel(fromChannel uint32, toChannel uint32, factor float64) uint8 {
	fromValue := float64(fromChannel >> 8)
	mixed := fromValue + (float64(toChannel>>8)-fromValue)*factor
	if mixed < 0 {
		mixed = 0
	}
	if mixed > 255 {
		mixed = 255
	}

	return uint8(mixed)
}

// fogBase draws the base view and fades every styled cell toward the surface color.
func (model *UIModel) fogBase(base string) string {
	canvas := lipgloss.NewCanvas(model.windowWidth, model.windowHeight)
	canvas.Compose(uv.NewStyledString(base))

	for y := 0; y < canvas.Height(); y++ {
		for x := 0; x < canvas.Width(); x++ {
			cell := canvas.CellAt(x, y)
			if cell == nil {
				continue
			}

			cell.Style.Fg = fadeToward(cell.Style.Fg, model.theme.Surface, fogOpaqueFactor)
			cell.Style.Bg = fadeToward(cell.Style.Bg, model.theme.Surface, fogOpaqueFactor)
			cell.Style.UnderlineColor = fadeToward(cell.Style.UnderlineColor, model.theme.Surface, fogOpaqueFactor)
			cell.Style.Attrs |= uv.AttrFaint
		}
	}

	return canvas.Render()
}
