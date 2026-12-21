package terminal

import "github.com/charmbracelet/x/ansi"

// QuerySequence returns the escape sequences that ask the terminal for its text-area pixel size, its cell size, and whether
// it supports the Kitty graphics protocol.
func QuerySequence() string {
	// TODO: Kitty 0.50 added a feature query (a=q,i=32,e=T,U=1) that reports Unicode placeholder support.
	// reference: https://sw.kovidgoyal.net/kitty/graphics-protocol/#querying-support-and-available-transmission-mediums
	graphicsQuery := ansi.KittyGraphics([]byte("AAAA"), "i=31", "s=1", "v=1", "a=q", "t=d", "f=24")

	return graphicsQuery + SizeQuerySequence()
}

// SizeQuerySequence returns the escape sequences that ask the terminal for its text-area pixel size and its cell size.
func SizeQuerySequence() string {
	return ansi.WindowOp(14) + ansi.WindowOp(16)
}
