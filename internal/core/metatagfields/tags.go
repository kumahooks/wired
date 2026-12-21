package metatagfields

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"wired/internal/core/audio"
)

// DisplayRows reduces the file's properties into the rows the views render.
func DisplayRows(metatags audio.Metatags) (trackRows []Row, releaseRows []Row) {
	for _, field := range tagFields {
		if field.Kind == TrackNumberKind {
			trackNumber, trackTotal, _ := trackNumberParts(metatags)
			rows := []Row{
				{Label: TrackNumberLabel, Value: trackNumber},
				{Label: TrackTotalLabel, Value: trackTotal},
			}

			if field.Card == TrackCard {
				trackRows = append(trackRows, rows...)
			} else {
				releaseRows = append(releaseRows, rows...)
			}

			continue
		}

		row := Row{Label: field.Label, Value: field.displayValue(metatags)}
		if field.Card == TrackCard {
			trackRows = append(trackRows, row)
		} else {
			releaseRows = append(releaseRows, row)
		}
	}

	return trackRows, releaseRows
}

// trackNumberParts splits the track position into its number and total, reporting whether the total lived inside the
// TRACKNUMBER property.
func trackNumberParts(metatags audio.Metatags) (trackNumber string, trackTotal string, totalEmbedded bool) {
	numberPart, embeddedTotal, _ := strings.Cut(firstNonEmptyValue(metatags[TrackNumberProperty]), "/")
	trackNumber = leadingDigits(strings.TrimSpace(numberPart))

	if embeddedTotal = leadingDigits(strings.TrimSpace(embeddedTotal)); embeddedTotal != "" {
		return trackNumber, embeddedTotal, true
	}

	trackTotal = leadingDigits(strings.TrimSpace(firstNonEmptyValue(metatags[TrackTotalProperty])))
	if trackTotal != "" {
		return trackNumber, trackTotal, false
	}

	trackTotal = leadingDigits(strings.TrimSpace(firstNonEmptyValue(metatags[AlternateTrackTotal])))
	return trackNumber, trackTotal, false
}

// trackTotalKey returns the total property the views prefer.
func trackTotalKey(metatags audio.Metatags) string {
	isTrackTotalEmpty := firstNonEmptyValue(metatags[TrackTotalProperty]) == ""
	isAlternateTrackTotalEmpty := firstNonEmptyValue(metatags[AlternateTrackTotal]) == ""
	if isTrackTotalEmpty && !isAlternateTrackTotalEmpty {
		return AlternateTrackTotal
	}

	return TrackTotalProperty
}

// leadingDigits returns the leading ASCII digits of value, capped at MaxTrackNumberDigits.
func leadingDigits(value string) string {
	digitCount := 0
	for digitCount < len(value) && digitCount < MaxTrackNumberDigits {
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

// joinedValues sanitizes the values, drops the empty ones, and joins the rest into a single, value-separated, line.
func joinedValues(values []string) string {
	sanitizedValues := make([]string, 0, len(values))
	for _, value := range values {
		cleanedValue := sanitizeInlineText(value)
		if cleanedValue == "" {
			continue
		}

		sanitizedValues = append(sanitizedValues, cleanedValue)
	}

	return truncateRunes(strings.Join(sanitizedValues, tagValueSeparator), MaxTagFieldRunes)
}

// sanitizeInlineText strips ANSI sequences and truncates the result to MaxTagFieldRunes.
func sanitizeInlineText(value string) string {
	sanitized := strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || unicode.Is(unicode.Bidi_Control, character) || character == '\u2028' ||
			character == '\u2029' {
			return ' '
		}

		return character
	}, ansi.Strip(value))
	sanitized = strings.Join(strings.Fields(sanitized), " ")

	return truncateRunes(sanitized, MaxTagFieldRunes)
}

// truncateRunes caps value at maxRunes runes, appending TruncationText when it cuts.
func truncateRunes(value string, maxRunes int) string {
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}

	return string(runes[:maxRunes]) + TruncationText
}
