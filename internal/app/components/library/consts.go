package library

// Layout constants for the library view.
const (
	screenPaddingVertically   = 1 // the blank rows kept above and below the screen content.
	screenPaddingHorizontally = 2 // the blank columns kept at the left and right of the screen content.
	headerLines               = 1 // the header's fixed line count.

	cardVerticalOverhead = 3 // the vertical space the card's borders and title line consume inside the card.
	borderWidth          = 2 // the horizontal space the card's left+right border consumes.

	minWindowWidth  = screenPaddingHorizontally*2 + 10            // the smallest width the screen renders its full layout at.
	minWindowHeight = screenPaddingVertically*2 + headerLines + 4 // the smallest height the screen renders its full layout at.
)

// Decorative constants for the library view.
const (
	headerTitle     = "library"            // the screen's title line.
	headerSeparator = " · "                // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "are you feel good?" // the subtitle next to the header title.

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the library."
)
