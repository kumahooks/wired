package metatags

import (
	"strings"

	"wired/internal/core/audio"
)

// editableFields reduces the tag table into the fields the edit inputs are seeded from, keyed by field, in render order.
func editableFields(metatags audio.FileMetatags) (map[editFieldKey]editField, []editFieldKey) {
	editFields := make(map[editFieldKey]editField, len(tagFields)+1)
	editOrder := make([]editFieldKey, 0, len(tagFields)+1)

	for _, field := range tagFields {
		if field.kind == trackNumberKind {
			trackNumberField, trackTotalField := trackNumberFields(metatags)

			editFields[trackNumberFieldKey] = trackNumberField
			editFields[trackTotalFieldKey] = trackTotalField
			editOrder = append(editOrder, trackNumberFieldKey, trackTotalFieldKey)

			continue
		}

		editFields[field.key] = editField{
			label:    field.label,
			card:     field.card,
			kind:     field.kind,
			property: field.property,
			value:    field.displayValue(metatags),
			mask:     field.editMask(),
		}

		editOrder = append(editOrder, field.key)
	}

	return editFields, editOrder
}

// trackNumberFields expands the track position into its number and total edit fields.
func trackNumberFields(metatags audio.FileMetatags) (editField, editField) {
	trackNumber, trackTotal, totalEmbedded := trackNumberParts(metatags)

	trackNumberField := editField{
		label:    trackNumberLabel,
		card:     releaseCard,
		kind:     singleValueKind,
		property: trackNumberProperty,
		value:    trackNumber,
		mask:     digitsMask,
	}

	trackTotalField := editField{
		label:         trackTotalLabel,
		card:          releaseCard,
		kind:          singleValueKind,
		property:      trackTotalKey(metatags),
		value:         trackTotal,
		mask:          digitsMask,
		totalEmbedded: totalEmbedded,
	}

	return trackNumberField, trackTotalField
}

// changes returns the property values the edited fields changed, keyed by property.
func (model *Model) changes() map[string][]string {
	propertyChanges := make(map[string][]string)

	for _, key := range model.editOrder {
		if key == trackNumberFieldKey || key == trackTotalFieldKey {
			continue
		}

		editInput := model.editInputs[key]
		field := editInput.field
		if key == dateFieldKey {
			model.addDateChanges(propertyChanges, editInput)
			continue
		}

		value := editInput.input.Value()
		if value == field.value {
			continue
		}

		writtenValue := field.mask.format(value)
		if field.kind == multiValueKind {
			propertyChanges[field.property] = splitValues(writtenValue)
			continue
		}

		propertyChanges[field.property] = singleValue(writtenValue)
	}

	model.addTrackPositionChanges(propertyChanges)

	return propertyChanges
}

// addDateChanges writes the date field into the property its value shape selects and clears the other.
func (model *Model) addDateChanges(propertyChanges map[string][]string, dateInput editInput) {
	field := dateInput.field
	rawValue := strings.TrimSpace(dateInput.input.Value())
	if rawValue == field.value {
		return
	}

	writtenValue := field.mask.format(rawValue)
	if writtenValue == "" {
		model.clearProperty(propertyChanges, dateProperty)
		model.clearProperty(propertyChanges, yearProperty)

		return
	}

	targetProperty := dateTargetProperty(writtenValue)
	propertyChanges[targetProperty] = singleValue(writtenValue)

	otherProperty := dateProperty
	if targetProperty == dateProperty {
		otherProperty = yearProperty
	}

	model.clearProperty(propertyChanges, otherProperty)
}

// clearProperty queues a property removal only when the opened metatags carry it.
func (model *Model) clearProperty(propertyChanges map[string][]string, property string) {
	if _, exists := model.metatags[property]; exists {
		propertyChanges[property] = nil
	}
}

// addTrackPositionChanges writes the changed halves of the track position and splits an embedded total into its own property.
func (model *Model) addTrackPositionChanges(propertyChanges map[string][]string) {
	numberInput, numberExists := model.editInputs[trackNumberFieldKey]
	totalInput, totalExists := model.editInputs[trackTotalFieldKey]
	if !numberExists || !totalExists {
		return
	}

	numberField := numberInput.field
	numberValue := numberInput.input.Value()
	numberChanged := numberValue != numberField.value
	writtenNumber := singleValue(digitsMask.format(numberValue))

	totalField := totalInput.field
	totalValue := totalInput.input.Value()
	totalChanged := totalValue != totalField.value
	writtenTotal := singleValue(digitsMask.format(totalValue))

	if totalField.totalEmbedded {
		if len(propertyChanges) == 0 && !numberChanged && !totalChanged {
			return
		}

		propertyChanges[trackNumberProperty] = writtenNumber
		propertyChanges[totalField.property] = writtenTotal

		return
	}

	if !numberChanged && !totalChanged {
		return
	}

	if numberChanged {
		propertyChanges[trackNumberProperty] = writtenNumber
	}
	if totalChanged {
		propertyChanges[totalField.property] = writtenTotal
	}
}

// dateTargetProperty returns the property a date value is written to. A bare four-digit year writes YEAR, any longer date
// writes DATE.
func dateTargetProperty(value string) string {
	if len(value) == yearDigits && isDigits(value) {
		return yearProperty
	}

	return dateProperty
}

// singleValue trims an edited field into its single property value. An empty field removes the property.
func singleValue(value string) []string {
	trimmedValue := strings.TrimSpace(value)
	if trimmedValue == "" {
		return nil
	}

	return []string{trimmedValue}
}

// splitValues splits a multi-value field on the input separator. An empty field removes the property.
func splitValues(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, multiValueInputSeparator)
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmedPart := strings.TrimSpace(part)
		if trimmedPart == "" {
			continue
		}

		values = append(values, trimmedPart)
	}

	return values
}
