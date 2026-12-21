package metatags

import (
	"strings"

	"wired/internal/core/metatagfields"
)

// validationError is one reason an edited draft cannot be saved.
type validationError struct {
	fieldKey metatagfields.FieldKey // fieldKey identifies the edit field the error belongs to.
	message  string                 // message is the message sent to the user.
}

// validationErrors returns one error per changed field whose value cannot be written.
func (model *Model) validationErrors() []validationError {
	validationErrors := make([]validationError, 0)

	for _, key := range model.editOrder {
		editInput := model.editInputs[key]

		field := editInput.field
		rawValue := strings.TrimSpace(editInput.input.Value())
		if rawValue == field.Value {
			continue
		}

		if message := field.ValidationMessage(field.Mask.Format(rawValue)); message != "" {
			validationErrors = append(validationErrors, validationError{fieldKey: key, message: message})
		}
	}

	return validationErrors
}
