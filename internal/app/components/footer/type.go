package footer

// Mode is the state of the playback the bar's mode text reflects.
type Mode int

const (
	ModeIdle    Mode = iota // no track is loaded or the last one finished playing.
	ModePlaying             // a track is playing.
	ModePaused              // a track is loaded and paused.
)

// modeText is the display text of each playback mode.
func (mode Mode) modeText() string {
	switch mode {
	case ModePlaying:
		return "Playing"
	case ModePaused:
		return "Paused"
	default:
		return "Idle"
	}
}

type Model struct {
	// rendered in the left corner of the bar
	mode          Mode   // the current mode of the playback (Idle, Playing, Paused).
	trackText     string // the currently playing track's title, empty when idle.
	volumeText    string // the playback volume as an icon plus percentage.
	appNameText   string // the music player's name.
	volumePercent int    // the last volume level.

	// nerdFont decides whether the volume icon uses Nerd Font or its the ASCII fallback.
	nerdFont bool

	// style is the styles (such as lipgloss colors) used in the view rendering.
	style Style
}
