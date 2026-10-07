package playlist

import (
	"wired/internal/app/components/card"
	"wired/internal/core/audio"
	"wired/internal/core/keymap"
)

// listCard holds the state of one card in the playlist view's card grid.
type listCard struct {
	card      *card.Model // the rendered card box.
	rows      []card.Row  // rows is the card's logical row list, the source of truth for navigation.
	cursor    int         // cursor is the focused row index within rows, -1 for no selection.
	cursorKey string      // cursorKey is the key of the row under the cursor.
}

// playMode is the playback order the queue follows.
type playMode uint8

const (
	PlayModeSequential playMode = iota // tracks play in queue order.
	PlayModeShuffle                    // tracks play in random order.
	PlayModeSingle                     // only the current track plays.
)

// playModeCount is the number of play modes.
const playModeCount = int(PlayModeSingle) + 1

// repeatMode is the queue's repeat behavior.
type repeatMode uint8

const (
	RepeatModeAll repeatMode = iota // the queue restarts from its head after the last track.
	RepeatModeOff                   // the queue does not repeat.
)

// repeatModeCount is the number of repeat modes.
const repeatModeCount = int(RepeatModeOff) + 1

type trackEntry struct {
	audioFile audio.AudioFile
}

type Model struct {
	playlistQueue []trackEntry // current playlist queue.
	playMode      playMode     // the playback order the queue follows.
	repeatMode    repeatMode   // the queue's repeat behavior.

	playedPath          string // the track currently or last played. It's the base AdvancePlayingTrack advances from.
	shuffleOrder        []int  // indices into playlistQueue for the current shuffle pass.
	shufflePosition     int    // the position the pass last returned. It's -1 before the pass's first track.
	shuffleQueueVersion uint64 // the queueVersion the current shuffle pass was seeded against.
	queueVersion        uint64 // bumped on every queue mutation.

	// publishTrackEnded is where the playlist publishes a naturally finished track's file path.
	publishTrackEnded func(trackPath string)

	// the card that renders the playlist queue rows.
	playlistCard listCard

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}

// queueColumn defines one queue card column, with its header label, its width weight percent relative to the other columns,
// its maximum cell width, and whether it receives the width freed by the other columns' caps.
type queueColumn struct {
	header          string // the column's header label.
	widthPercent    int    // the column's width weight percent.
	maxWidth        int    // the column's maximum cell width with 0 meaning unbounded.
	absorbsOverflow bool   // whether the column receives width freed by the other columns' caps.
}
