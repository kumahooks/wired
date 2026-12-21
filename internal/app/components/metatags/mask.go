package metatags

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// accepts reports whether the mask takes the character.
func (mask editMask) accepts(character rune) bool {
	switch mask {
	case digitsMask, dateMask:
		return character >= '0' && character <= '9'
	default:
		return true
	}
}

// acceptsText reports whether every character of text passes the mask.
func (mask editMask) acceptsText(text string) bool {
	for _, character := range text {
		if !mask.accepts(character) {
			return false
		}
	}

	return true
}

// apply drops every character the mask does not take.
func (mask editMask) apply(text string) string {
	if mask == freeTextMask {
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

// format rewrites the value into the mask's display form.
func (mask editMask) format(value string) string {
	if mask == dateMask {
		return formatDate(value)
	}

	return value
}

// filterMessage drops the characters a message would type that the mask does not take.
func (mask editMask) filterMessage(message tea.Msg) tea.Msg {
	switch message := message.(type) {
	case tea.KeyPressMsg:
		if message.Text == "" || mask.acceptsText(message.Text) {
			return message
		}

		return nil
	case tea.PasteMsg:
		pastedText := mask.apply(message.Content)
		if pastedText == "" {
			return nil
		}

		return tea.PasteMsg{Content: pastedText}
	default:
		return message
	}
}

// charLimit returns the input's character limit.
func (mask editMask) charLimit() int {
	if mask == digitsMask {
		return maxTrackNumberDigits
	}

	return maxTagFieldRunes
}

// formatDate keeps the first maxDateDigits digits of value and inserts the '-' separators.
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

// digitsBeforePosition counts the digits of value before the rune position.
func digitsBeforePosition(value string, position int) int {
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

// positionAfterDigits returns the rune position right after the digitCount-th digit of value.
func positionAfterDigits(value string, digitCount int) int {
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
