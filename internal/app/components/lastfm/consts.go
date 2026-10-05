package lastfm

// Layout constants for the last.fm view.
const (
	compactGridWidth  = 30
	compactGridHeight = 30
)

// Decorative constants for the last.fm view.
const (
	headerTitle     = "last.fm"                                  // the screen's title line.
	headerSeparator = " · "                                      // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "they don't sleep anymore on the beach..." // the subtitle next to the header title.

	buttonSpacing           = " "                     // the spacing string between every action button.
	authGetTokenLabel       = "authenticate last.fm"  // the "authenticate last.fm" button's label.
	authCancelGetTokenLabel = "abort authentication"  // the "abort authentication" button's label.
	authEraseSessionLabel   = "clear last.fm session" // the "clear last.fm session" button's label.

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
