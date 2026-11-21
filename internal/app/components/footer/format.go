package footer

// formatVolumeIcon returns the icon for a 0 to 100 percent volume level.
func formatVolumeIcon(percent int, nerdFont bool) string {
	if nerdFont {
		return volumeIconFor(percent, volumeIconMuted, volumeIconLow, volumeIconHigh)
	}

	return volumeIconFor(percent, volumeIconMutedASCII, volumeIconLowASCII, volumeIconHighASCII)
}

// volumeIconFor picks the icon for a 0 to 100 percent volume level from the given glyph set.
func volumeIconFor(percent int, muted string, low string, high string) string {
	switch {
	case percent <= 0:
		return muted
	case percent <= 50:
		return low
	default:
		return high
	}
}
