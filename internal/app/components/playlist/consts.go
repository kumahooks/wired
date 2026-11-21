package playlist

// Layout constants for the playlist view.
const (
	screenPaddingHeight = 1 // the blank rows kept above and below the screen content.
	screenPaddingWidth  = 2 // the blank columns kept at the left and right of the screen content.
	headerHeight        = 1 // the header's fixed height.

	// minimumUsableCardWidth is the smallest width a single card renders its rows at:
	// the card's border plus an arbitrary amount of content columns.
	minimumUsableCardWidth = 2 + 6
	// minWindowWidth is the smallest width the screen renders its full layout at.
	minWindowWidth = screenPaddingWidth*2 + minimumUsableCardWidth*2
	// minWindowHeight is the smallest height the screen renders its full layout at:
	// the screen padding, the header, and a card's top and bottom border plus an arbitrary amount of content rows.
	minWindowHeight = screenPaddingHeight*2 + headerHeight + 2 + 2
)

// Decorative constants for the playlist view.
const (
	headerTitle     = "playlist"                                // the screen's title line.
	headerSeparator = " · "                                     // the screen's title separator, between the title and the subtitle.
	headerSubtitle  = "alrighty then, picture this if you will" // the subtitle next to the header title.

	// the fallback message rendered on tiny windows.
	smallWindowText = "the window is too small to render the playlist."

	// the hint rendered inside the queue card when the queue holds no tracks.
	emptyQueueHint = "the queue is empty~ enqueue tracks from the library. owo"

	sequentialModeLabel = "sequential" // the label of the sequential play mode.
	shuffleModeLabel    = "shuffle"    // the label of the shuffle play mode.
	singleModeLabel     = "single"     // the label of the single play mode.

	repeatAllModeLabel = "repeat"    // the label of the repeat all mode.
	repeatOffModeLabel = "no repeat" // the label of the repeat off mode.

	playingTrackGlyph = "▶"  // the glyph rendered in the index column of the currently playing track.
	missingTagValue   = "--" // the placeholder rendered in a cell whose underlying tag is missing.
)

// Persisted mode keys.
const (
	playModeSequentialKey = "sequential" // the sequential play mode's persisted key.
	playModeShuffleKey    = "shuffle"    // the shuffle play mode's persisted key.
	playModeSingleKey     = "single"     // the single play mode's persisted key.

	repeatModeAllKey = "all" // the repeat all mode's persisted key.
	repeatModeOffKey = "off" // the repeat off mode's persisted key.
)

// noShufflePosition marks a pass that has not returned its first track yet.
const noShufflePosition = -1

// queueColumns defines the queue card's columns, in render order.
var queueColumns = []queueColumn{
	{header: "#", widthPercent: 5},
	{header: "title", widthPercent: 19, absorbsOverflow: true},
	{header: "album", widthPercent: 19, absorbsOverflow: true},
	{header: "artist", widthPercent: 19},
	{header: "len", widthPercent: 6, maxWidth: 7},
	{header: "fmt", widthPercent: 6, maxWidth: 7},
	{header: "rate", widthPercent: 8, maxWidth: 10},
	{header: "bitrate", widthPercent: 9, maxWidth: 10},
	{header: "size", widthPercent: 9, maxWidth: 11},
}
