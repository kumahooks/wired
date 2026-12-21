package metatagfields

import "strings"

// AcceptsText reports whether every character of text passes the mask.
func (mask Mask) AcceptsText(text string) bool {
	for _, character := range text {
		if !mask.accepts(character) {
			return false
		}
	}

	return true
}

// Apply drops every character the mask does not take.
func (mask Mask) Apply(text string) string {
	if mask == FreeTextMask {
		return text
	}

	var maskedText strings.Builder
	for _, character := range text {
		if mask.accepts(character) {
			maskedText.WriteRune(character)
		}
	}

	return maskedText.String()
}

// Format rewrites the value into the mask's display form.
func (mask Mask) Format(value string) string {
	if mask == DateMask {
		return formatDate(value)
	}

	return value
}

// CharLimit returns the input's character limit.
func (mask Mask) CharLimit() int {
	if mask == DigitsMask {
		return MaxTrackNumberDigits
	}

	return MaxTagFieldRunes
}

// DigitsBeforePosition counts the digits of value before the rune position.
func DigitsBeforePosition(value string, position int) int {
	digitCount := 0
	for index, character := range []rune(value) {
		if index >= position {
			break
		}

		if character >= '0' && character <= '9' {
			digitCount++
		}
	}

	return digitCount
}

// PositionAfterDigits returns the rune position right after the given digit of value.
func PositionAfterDigits(value string, digitCount int) int {
	valueRunes := []rune(value)
	if digitCount <= 0 {
		return 0
	}

	countedDigits := 0
	for index, character := range valueRunes {
		if character < '0' || character > '9' {
			continue
		}

		countedDigits++
		if countedDigits == digitCount {
			return index + 1
		}
	}

	return len(valueRunes)
}

// accepts reports whether the mask takes the character.
func (mask Mask) accepts(character rune) bool {
	switch mask {
	case DigitsMask, DateMask:
		return character >= '0' && character <= '9'
	default:
		return true
	}
}

// formatDate keeps the first maxDateDigits digits of value and inserts the date separators.
func formatDate(value string) string {
	digits := make([]rune, 0, maxDateDigits)
	for _, character := range value {
		if character < '0' || character > '9' {
			continue
		}

		digits = append(digits, character)
		if len(digits) == maxDateDigits {
			break
		}
	}

	var formattedDate strings.Builder
	for index, digit := range digits {
		if index == 4 || index == 6 {
			formattedDate.WriteByte('-')
		}

		formattedDate.WriteRune(digit)
	}

	return formattedDate.String()
}
