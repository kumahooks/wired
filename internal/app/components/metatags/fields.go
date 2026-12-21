package metatags

import (
	"strings"

	"wired/internal/core/metatagfields"
)

// changes returns the property values the edited fields changed, keyed by property.
func (model *Model) changes() map[string][]string {
	fieldValues := make(map[metatagfields.FieldKey]string)

	for _, key := range model.editOrder {
		if key == metatagfields.TrackNumberFieldKey || key == metatagfields.TrackTotalFieldKey {
			continue
		}

		editInput := model.editInputs[key]
		field := editInput.field
		if key == metatagfields.DateFieldKey {
			rawValue := strings.TrimSpace(editInput.input.Value())
			if rawValue == field.Value {
				continue
			}

			fieldValues[key] = rawValue
			continue
		}

		value := editInput.input.Value()
		if value == field.Value {
			continue
		}

		fieldValues[key] = value
	}

	numberInput, numberExists := model.editInputs[metatagfields.TrackNumberFieldKey]
	totalInput, totalExists := model.editInputs[metatagfields.TrackTotalFieldKey]
	if numberExists && totalExists {
		numberField := numberInput.field
		numberValue := numberInput.input.Value()
		numberChanged := numberValue != numberField.Value
		if numberChanged {
			fieldValues[metatagfields.TrackNumberFieldKey] = numberValue
		}

		totalField := totalInput.field
		totalValue := totalInput.input.Value()
		totalChanged := totalValue != totalField.Value
		if totalChanged {
			fieldValues[metatagfields.TrackTotalFieldKey] = totalValue
		}

		if totalField.TotalEmbedded && len(fieldValues) > 0 && !numberChanged && !totalChanged {
			fieldValues[metatagfields.TrackNumberFieldKey] = numberValue
		}
	}

	return metatagfields.PropertyChanges(model.metatags, fieldValues)
}
