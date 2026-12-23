package logs

// Layout constants for the logs view.
const (
	screenPaddingHeight = 1 // the blank rows kept above and below the screen content.
	screenPaddingWidth  = 2 // the blank columns kept at the left and right of the screen content.
	headerHeight        = 1 // the header's fixed height.

	// the smallest width the log card renders its rows at:
	// the card's border plus an arbitrary amount of content columns.
	minimumUsableCardWidth = 2 + 6
	// minWindowWidth is the smallest width the screen renders its full layout at.
	minWindowWidth = screenPaddingWidth*2 + minimumUsableCardWidth
	// minWindowHeight is the smallest height the screen renders its full layout at:
	// the screen padding, the header, and a card's top and bottom border plus an arbitrary amount of content rows.
	minWindowHeight = screenPaddingHeight*2 + headerHeight + 2 + 2
)

// Decorative constants for the logs view.
const (
	headerTitle     = "logs"                                        // the screen's title line.
	headerSeparator = " · "                                         // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "what is essential is invisible to the eye"   // the subtitle next to the header title.
	smallWindowText = "the window is too small to render the logs." // the fallback message rendered on tiny windows.

	// the hint rendered inside the card when there is no log.
	emptyLogsHint = "no logs yet~"
)
