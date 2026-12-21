package metatagfields

import (
	"fmt"
	"time"
)

const (
	digitsValidationText = "the %s only takes digits x_x"                      // the failure copy of a field that takes digits only.
	DateValidationText   = "the date must be YYYY, YYYY-MM, or YYYY-MM-DD x_x" // the failure copy of the release date.
)

// ValidationMessage returns the reason an edited value cannot be written, or the empty string.
func (field Field) ValidationMessage(value string) string {
	if value == "" {
		return ""
	}

	switch field.Mask {
	case DigitsMask:
		if len(value) > MaxTrackNumberDigits || !isDigits(value) {
			return fmt.Sprintf(digitsValidationText, field.Label)
		}
	case DateMask:
		return dateValidationMessage(value)
	}

	return ""
}

// dateValidationMessage returns the reason a date cannot be written, or the empty string.
func dateValidationMessage(value string) string {
	for _, layout := range [...]string{"2006", "2006-01", "2006-01-02"} {
		if _, err := time.Parse(layout, value); err == nil {
			return ""
		}
	}

	return DateValidationText
}

// isDigits reports whether value holds at least one character and only ASCII digits.
func isDigits(value string) bool {
	if value == "" {
		return false
	}

	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}

	return true
}
