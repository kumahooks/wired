package initializing

// Layout constants for the init card.
const (
	logAreaWidth       = 59
	maxVisibleLogLines = 5
	buttonSpacing      = " "
	hintSeparator      = " · "

	minWindowWidth  = logAreaWidth + 4
	minWindowHeight = maxVisibleLogLines + 8
	smallWindowText = "the window is too small to start wire(d)."
)

// Button labels for the init card's action row.
const (
	reloadConfigButtonLabel        = "reload config"
	openConfigDirectoryButtonLabel = "open config"
	proceedButtonLabel             = "proceed"
)
