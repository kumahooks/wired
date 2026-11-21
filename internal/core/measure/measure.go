// Package measure provides size checks for rendered terminal content.
package measure

import "charm.land/lipgloss/v2"

// Fits reports whether rendered content fits inside a box of the given width and height.
func Fits(content string, width int, height int) bool {
	contentWidth, contentHeight := lipgloss.Size(content)
	return contentWidth <= width && contentHeight <= height
}
