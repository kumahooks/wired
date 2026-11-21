package audio

import "fmt"

// the placeholder rendered when a track length is missing.
const missingLengthValue = "--"

// FormatTrackLength renders a track length in seconds as m:ss, h:mm:ss past an hour.
func FormatTrackLength(lengthSeconds int) string {
	if lengthSeconds <= 0 {
		return missingLengthValue
	}

	hours := lengthSeconds / 3600
	minutes := lengthSeconds % 3600 / 60
	seconds := lengthSeconds % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}

	return fmt.Sprintf("%d:%02d", minutes, seconds)
}
