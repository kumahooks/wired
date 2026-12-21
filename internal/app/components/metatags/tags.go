package metatags

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"wired/internal/core/audio"
)

// tagFields are the tags the card shows and edits, in render order.
var tagFields = []tagField{
	{key: titleFieldKey, label: titleLabel, card: trackCard, kind: singleValueKind, property: titleProperty},
	{key: albumFieldKey, label: albumLabel, card: trackCard, kind: singleValueKind, property: albumProperty},
	{key: artistFieldKey, label: artistLabel, card: trackCard, kind: singleValueKind, property: artistProperty},
	{
		key:      albumArtistFieldKey,
		label:    albumArtistLabel,
		card:     trackCard,
		kind:     singleValueKind,
		property: albumArtistProperty,
	},
	{key: artistsFieldKey, label: artistsLabel, card: trackCard, kind: multiValueKind, property: artistsProperty},

	{
		key:      trackNumberFieldKey,
		label:    trackNumberLabel,
		card:     releaseCard,
		kind:     trackNumberKind,
		property: trackNumberProperty,
	},
	{key: dateFieldKey, label: dateLabel, card: releaseCard, kind: dateKind, property: dateProperty},
	{key: labelFieldKey, label: labelLabel, card: releaseCard, kind: singleValueKind, property: labelProperty},
	{key: genreFieldKey, label: genreLabel, card: releaseCard, kind: multiValueKind, property: genreProperty},
}

// displayRows reduces the file's properties into the cards the view renders.
func displayRows(metatags audio.FileMetatags) (trackRows []tagRow, releaseRows []tagRow) {
	for _, field := range tagFields {
		if field.kind == trackNumberKind {
			trackNumber, trackTotal, _ := trackNumberParts(metatags)
			rows := []tagRow{
				{label: trackNumberLabel, value: trackNumber},
				{label: trackTotalLabel, value: trackTotal},
			}

			if field.card == trackCard {
				trackRows = append(trackRows, rows...)
			} else {
				releaseRows = append(releaseRows, rows...)
			}

			continue
		}

		row := tagRow{label: field.label, value: field.displayValue(metatags)}

		if field.card == trackCard {
			trackRows = append(trackRows, row)
			continue
		}

		releaseRows = append(releaseRows, row)
	}

	return trackRows, releaseRows
}

// displayValue returns the value the field's display row renders and its edit input is seeded with.
func (field tagField) displayValue(metatags audio.FileMetatags) string {
	switch field.kind {
	case multiValueKind:
		return joinedValues(metatags[field.property])
	case dateKind:
		if value := firstNonEmptyValue(metatags[dateProperty]); value != "" {
			return value
		}

		return firstNonEmptyValue(metatags[yearProperty])
	default:
		return firstNonEmptyValue(metatags[field.property])
	}
}

// editMask returns the character set the field's edit input takes.
func (field tagField) editMask() editMask {
	if field.kind == dateKind {
		return dateMask
	}

	return freeTextMask
}

// trackTotalKey returns the total property the card prefers.
func trackTotalKey(metatags audio.FileMetatags) string {
	if firstNonEmptyValue(metatags[trackTotalProperty]) == "" &&
		firstNonEmptyValue(metatags[alternateTrackTotal]) != "" {
		return alternateTrackTotal
	}

	return trackTotalProperty
}

// trackNumberParts splits the track position into its number and total, reporting whether the total lived inside the TRACKNUMBER property.
func trackNumberParts(metatags audio.FileMetatags) (trackNumber string, trackTotal string, totalEmbedded bool) {
	numberPart, embeddedTotal, _ := strings.Cut(firstNonEmptyValue(metatags[trackNumberProperty]), "/")
	trackNumber = leadingDigits(strings.TrimSpace(numberPart))

	if embeddedTotal = leadingDigits(strings.TrimSpace(embeddedTotal)); embeddedTotal != "" {
		return trackNumber, embeddedTotal, true
	}

	trackTotal = leadingDigits(strings.TrimSpace(firstNonEmptyValue(metatags[trackTotalProperty])))
	if trackTotal != "" {
		return trackNumber, trackTotal, false
	}

	trackTotal = leadingDigits(strings.TrimSpace(firstNonEmptyValue(metatags[alternateTrackTotal])))
	return trackNumber, trackTotal, false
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
