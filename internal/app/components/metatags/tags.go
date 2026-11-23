package metatags

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"wired/internal/core/audio"
)

// displayRows reduces the file's properties into the curated cards the view renders.
func displayRows(metatags audio.FileMetatags) (trackRows []tagRow, releaseRows []tagRow) {
	trackRows = []tagRow{
		{label: titleLabel, value: joinedValues(metatags[titleProperty])},
		{label: albumLabel, value: joinedValues(metatags[albumProperty])},
		{label: artistLabel, value: joinedValues(metatags[artistProperty])},
		{label: albumArtistLabel, value: joinedValues(metatags[albumArtistProperty])},
		{label: artistsLabel, value: joinedValues(metatags[artistsProperty])},
	}

	date := joinedValues(metatags[dateProperty])
	if date == "" {
		date = joinedValues(metatags[yearProperty])
	}

	releaseRows = []tagRow{
		{label: trackNumberLabel, value: formatTrackNumber(metatags)},
		{label: dateLabel, value: date},
		{label: labelLabel, value: joinedValues(metatags[labelProperty])},
		{label: genreLabel, value: joinedValues(metatags[genreProperty])},
	}

	return trackRows, releaseRows
}

// formatTrackNumber renders the track position as "{number}/{total}".
func formatTrackNumber(metatags audio.FileMetatags) string {
	trackNumber, embeddedTotal, _ := strings.Cut(firstNonEmptyValue(metatags[trackNumberProperty]), "/")
	trackNumber = leadingDigits(strings.TrimSpace(trackNumber))
	if trackNumber == "" {
		return ""
	}

	if embeddedTotal == "" {
		embeddedTotal = firstNonEmptyValue(metatags[trackTotalProperty])
	}
	if embeddedTotal == "" {
		embeddedTotal = firstNonEmptyValue(metatags[alternateTrackTotal])
	}

	embeddedTotal = leadingDigits(strings.TrimSpace(embeddedTotal))
	if embeddedTotal == "" {
		return trackNumber
	}

	return trackNumber + "/" + embeddedTotal
}

// leadingDigits returns the leading ASCII digits of value, capped at maxTrackNumberDigits.
func leadingDigits(value string) string {
	digitCount := 0
	for digitCount < len(value) && digitCount < maxTrackNumberDigits {
		if value[digitCount] < '0' || value[digitCount] > '9' {
			break
		}

		digitCount++
	}

	return value[:digitCount]
}

// firstNonEmptyValue returns the first value that survives sanitization, or the empty string.
func firstNonEmptyValue(values []string) string {
	for _, value := range values {
		cleanedValue := sanitizeInlineText(value)
		if cleanedValue != "" {
			return cleanedValue
		}
	}

	return ""
}

// joinedValues sanitizes the values, drops the empty ones, and joins the rest into a single line separated by tagValueSeparator.
func joinedValues(values []string) string {
	sanitizedValues := make([]string, 0, len(values))
	for _, value := range values {
		cleanedValue := sanitizeInlineText(value)
		if cleanedValue == "" {
			continue
		}

		sanitizedValues = append(sanitizedValues, cleanedValue)
	}

	return truncateRunes(strings.Join(sanitizedValues, tagValueSeparator), maxTagFieldRunes)
}

// sanitizeInlineText strips ANSI sequences and truncates the result to maxTagFieldRunes.
func sanitizeInlineText(value string) string {
	sanitized := strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || unicode.Is(unicode.Bidi_Control, character) || character == '\u2028' ||
			character == '\u2029' {
			return ' '
		}

		return character
	}, ansi.Strip(value))
	sanitized = strings.Join(strings.Fields(sanitized), " ")

	return truncateRunes(sanitized, maxTagFieldRunes)
}

// truncateRunes caps value at maxRunes runes, appending truncationText when it cuts.
func truncateRunes(value string, maxRunes int) string {
	if utf8.RuneCountInString(value) <= maxRunes {
		return value
	}

	return string([]rune(value)[:maxRunes]) + truncationText
}
