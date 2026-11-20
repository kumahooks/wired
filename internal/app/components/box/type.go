package box

import "charm.land/lipgloss/v2"

// Direction marks from which corner the bottom border's texts are rendered.
type Direction uint8

const (
	LeftToRight Direction = iota // texts fill from the left corner toward the right.
	RightToLeft                  // texts fill from the right corner toward the left.
)

// Options configures a box render.
type Options struct {
	Width       int            // the box's total width in terminal cells, border included.
	Height      int            // the box's total height in terminal cells, border included.
	Border      lipgloss.Style // the box's border color and attributes.
	BottomTexts []string       // the optional texts embedded in the bottom border, in render order.
	Direction   Direction      // which corner the bottom border's texts fill from.
}
