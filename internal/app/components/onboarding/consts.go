package onboarding

// Layout constants for the onboarding card.
const (
	cardWidth          = 64 // the content width the card's text wraps to.
	bodyHeight         = 13 // the fixed number of rows the page heading and prose occupy.
	bodyVerticalChrome = 8  // the rows the header, gaps, button, hint, and border take around the body.
	hintGapWidth       = 2  // the blank columns between the hint line and the page counter.
)

// Decorative constants for the onboarding card.
const (
	headerTitle     = "onboarding"                      // the card's title.
	headerSubtitle  = "nothingness, the absolute truth" // the subtitle next to the card title.
	headerSeparator = " · "                             // the separator between a title and its subtitle.
	buttonLabel     = "stop seeing this"                // the card's single button.
	hintSeparator   = " · "                             // the separator between the hint line's items.

	// the confirm dialog opened by the button.
	disableDialogText  = "stop showing onboarding on startup?"
	dialogConfirmLabel = "yes"
	dialogCancelLabel  = "no"

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the onboarding."
)

// Overlay constants for the onboarding card.
const (
	frameHorizontalPadding = 2                            // the blank columns the overlay card keeps on each side of its content.
	frameOverhead          = 2*frameHorizontalPadding + 2 // the horizontal space the card's border and padding add around its content.
	zIndex                 = 20                           // the onboarding card's z-order in the overlay compositor.
)
