package playlist

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"wired/internal/core/audio"
)

// trackCells renders one track's cell texts, in queue card column order.
func trackCells(audioFile *audio.AudioFile, indexText string) []string {
	return []string{
		indexText,
		audio.TrackTitle(audioFile),
		formatStringValue(audioFile.Album),
		formatStringValue(audioFile.Artist),
		formatTrackLength(audioFile.Length),
		formatTrackExtension(audioFile.Path),
		formatTrackSampleRate(audioFile.Samplerate),
		formatTrackBitrate(audioFile.Bitrate),
		audio.GetReadableByteSize(audioFile.SizeBytes),
	}
}

func formatStringValue(value string) string {
	if value == "" {
		return missingTagValue
	}

	return value
}

// formatTrackLength renders a track length in seconds as m:ss, or h:mm:ss past an hour.
func formatTrackLength(lengthSeconds int) string {
	if lengthSeconds <= 0 {
		return missingTagValue
	}

	hours := lengthSeconds / 3600
	minutes := lengthSeconds % 3600 / 60
	seconds := lengthSeconds % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}

	return fmt.Sprintf("%d:%02d", minutes, seconds)
}

// formatTrackExtension renders the track's file extension without the dot.
func formatTrackExtension(trackPath string) string {
	extension := strings.TrimPrefix(filepath.Ext(trackPath), ".")
	if extension == "" {
		return missingTagValue
	}

	return extension
}

// formatTrackSampleRate renders a sample rate in Hz as kHz with one decimal.
func formatTrackSampleRate(sampleRateHz int) string {
	if sampleRateHz <= 0 {
		return missingTagValue
	}

	khz := strconv.Itoa(sampleRateHz / 1000)
	fraction := sampleRateHz % 1000 / 100

	return khz + "." + strconv.Itoa(fraction) + "kHz"
}

// formatTrackBitrate renders a bitrate in kbps.
func formatTrackBitrate(bitrateKbps int) string {
	if bitrateKbps <= 0 {
		return missingTagValue
	}

	return strconv.Itoa(bitrateKbps) + "kbps"
}
