package footer

type Model struct {
	// rendered in the left corner of the bar
	modeText    string // represents the current mode of the playback (Idle, Playing, Paused).
	middleText  string // represents the text rendered within modeText and appNameText.
	appNameText string // represents the music player's name.

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
