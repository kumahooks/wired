package metatags

import (
	"fmt"
	"strings"
	"time"
)

const (
	digitsValidationText = "the %s only takes digits x_x"                      // the failure copy of a field that takes digits only.
	dateValidationText   = "the date must be YYYY, YYYY-MM, or YYYY-MM-DD x_x" // the failure copy of the release date.
)

// validationError is one reason an edited draft cannot be saved.
type validationError struct {
	fieldKey editFieldKey // fieldKey identifies the edit field the error belongs to.
	message  string       // message is the message sent to the user.
}

// validationErrors returns one error per changed field whose value cannot be written.
func (model *Model) validationErrors() []validationError {
	validationErrors := make([]validationError, 0)

	for _, key := range model.editOrder {
		editInput := model.editInputs[key]

		field := editInput.field
		rawValue := strings.TrimSpace(editInput.input.Value())
		if rawValue == field.value {
			continue
		}

		if message := field.validationMessage(field.mask.format(rawValue)); message != "" {
			validationErrors = append(validationErrors, validationError{fieldKey: key, message: message})
		}
	}

	return validationErrors
}

// validationMessage returns the reason an edited value cannot be written, or the empty string.
func (field editField) validationMessage(value string) string {
	if value == "" {
		return ""
	}

	switch field.mask {
	case digitsMask:
		if len(value) > maxTrackNumberDigits || !isDigits(value) {
			return fmt.Sprintf(digitsValidationText, field.label)
		}
	case dateMask:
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

	return dateValidationText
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
