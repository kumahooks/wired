package notification

import "time"

// Lifetime is how long a notification stays visible after being pushed.
const Lifetime = 4 * time.Second

// Layout constants for the notification dialog card.
const (
	// maxContentHeight is the maximum number of wrapped text lines a card shows.
	maxContentHeight = 3

	// cardBorderWidth is the total horizontal space the card's border occupies.
	cardBorderWidth = 2

	// cardPaddingWidth is the blank columns the card keeps on each side of its content.
	cardPaddingWidth = 1

	// screenPaddingWidth is the horizontal padding between the notification and the window.
	screenPaddingWidth = 2

	// maxRenderedNotifications simply represents the maximum amount of stacked vertical cards at once.
	maxNotifications = 4

	// zIndex is the card's z-order in the overlay compositor.
	zIndex = 30
)
