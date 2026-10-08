package lastfm

// Layout constants for the last.fm view.
const (
	headerHeight     = 1  // the header's fixed height.
	authCardWidth    = 34 // the pinned width of the account card.
	authStatusHeight = 2  // the fixed height of the auth status block below the grid.

	// the content sizes the account grid needs to render.
	compactGridBodyWidth  = authCardWidth // the smallest content width the full grid fits in.
	compactGridBodyHeight = 30            // the smallest content height the grid itself fits in.

	// the window sizes at which the framed card fits.
	minimumGridHeight = headerHeight + compactGridBodyHeight + frameVerticalOverhead
	compactGridHeight = headerHeight + compactGridBodyHeight + authStatusHeight + frameVerticalOverhead
	compactGridWidth  = compactGridBodyWidth + frameOverhead
)

// Decorative constants for the last.fm view.
const (
	headerTitle     = "last.fm"                                  // the screen's title line.
	headerSeparator = " · "                                      // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "they don't sleep anymore on the beach..." // the subtitle next to the header title.

	buttonSpacing           = " "                    // the spacing string between every action button.
	authGetTokenLabel       = "authenticate"         // the "authenticate" button's label.
	authCancelGetTokenLabel = "abort authentication" // the "abort authentication" button's label.
	authEraseSessionLabel   = "clear session"        // the "clear session" button's label.

	// the account card's "username" label and its empty-value placeholder.
	usernameLabel      = "Username:"
	usernameEmptyValue = "--"

	// the confirm dialog opened by the action buttons.
	getTokenDialogText       = "start authentication with last.fm?"
	cancelGetTokenDialogText = "are you sure you want to cancel the ongoing authentication?"
	clearSessionDialogText   = "are you sure you want to clear the current last.fm session? you will need to log in again in the future!"
	dialogConfirmLabel       = "yes"
	dialogCancelLabel        = "no"

	// authenticatingStatusText is the status line rendered while a get-token request is ongoing.
	authenticatingStatusText = "authenticating"

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the last.fm view."
)

// Overlay constants for the last.fm card.
const (
	frameHorizontalPadding = 1                            // the blank columns the overlay card keeps on each side of its content.
	frameVerticalOverhead  = 2                            // the top and bottom border rows the frame adds around its content.
	frameOverhead          = 2*frameHorizontalPadding + 2 // the horizontal space the card's border and padding add around its content.
	zIndex                 = 20                           // the last.fm card's z-order in the overlay compositor.
)
