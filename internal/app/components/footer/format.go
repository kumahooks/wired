package footer

// formatVolumeIcon returns the icon for a 0 to 100 percent volume level.
func formatVolumeIcon(percent int) string {
	switch {
	case percent <= 0:
		return volumeIconMuted
	case percent <= 50:
		return volumeIconLow
	default:
		return volumeIconHigh
	}
}
