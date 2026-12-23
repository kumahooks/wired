package logs

import (
	"wired/internal/app/components/card"
	"wired/internal/core/keymap"
	"wired/internal/core/logging"
)

type Model struct {
	logger *logging.Logger // logger is the shared centralized log service read on every refresh.

	loggerNext  uint64 // the logger's append sequence at the last snapshot.
	hasSnapshot bool   // reports whether the model refreshed at least once.

	card       *card.Model // card renders the log rows.
	rows       []card.Row  // rows is the card's logical row list, the source of truth for navigation.
	cursor     int         // cursor is the focused row index within rows, -1 for no selection.
	cursorKey  string      // cursorKey is the key of the row under the cursor.
	followTail bool        // followTail pins the cursor to the newest log row while logs are appended.

	// keymap is used to properly map actions.
	keyMap keymap.KeyMap

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
