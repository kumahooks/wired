// Package metatagfields defines the editable metatag fields shared by the metatags and MusicBrainz views.
package metatagfields

import (
	"strings"

	"wired/internal/core/audio"
)

// tagFields are the tags the views show and edit, in render order.
var tagFields = []tagField{
	{Key: TitleFieldKey, Label: TitleLabel, Card: TrackCard, Kind: SingleValueKind, Property: TitleProperty},
	{Key: AlbumFieldKey, Label: AlbumLabel, Card: TrackCard, Kind: SingleValueKind, Property: AlbumProperty},
	{Key: ArtistFieldKey, Label: ArtistLabel, Card: TrackCard, Kind: SingleValueKind, Property: ArtistProperty},
	{
		Key:      AlbumArtistFieldKey,
		Label:    AlbumArtistLabel,
		Card:     TrackCard,
		Kind:     SingleValueKind,
		Property: AlbumArtistProperty,
	},
	{Key: ArtistsFieldKey, Label: ArtistsLabel, Card: TrackCard, Kind: MultiValueKind, Property: ArtistsProperty},

	{
		Key:      TrackNumberFieldKey,
		Label:    TrackNumberLabel,
		Card:     ReleaseCard,
		Kind:     TrackNumberKind,
		Property: TrackNumberProperty,
	},
	{Key: DateFieldKey, Label: DateLabel, Card: ReleaseCard, Kind: DateKind, Property: DateProperty},
	{Key: LabelFieldKey, Label: LabelLabel, Card: ReleaseCard, Kind: SingleValueKind, Property: LabelProperty},
	{Key: GenreFieldKey, Label: GenreLabel, Card: ReleaseCard, Kind: MultiValueKind, Property: GenreProperty},
}

// EditableFields reduces the tag table into the fields edit inputs and MusicBrainz diffs are seeded from.
func EditableFields(metatags audio.Metatags) (map[FieldKey]Field, []FieldKey) {
	fields := make(map[FieldKey]Field, len(tagFields)+1)
	order := make([]FieldKey, 0, len(tagFields)+1)

	for _, field := range tagFields {
		if field.Kind == TrackNumberKind {
			trackNumberField, trackTotalField := trackNumberFields(metatags)

			fields[TrackNumberFieldKey] = trackNumberField
			fields[TrackTotalFieldKey] = trackTotalField
			order = append(order, TrackNumberFieldKey, TrackTotalFieldKey)

			continue
		}

		fields[field.Key] = Field{
			Label:    field.Label,
			Card:     field.Card,
			Kind:     field.Kind,
			Property: field.Property,
			Value:    field.displayValue(metatags),
			Mask:     field.editMask(),
		}

		order = append(order, field.Key)
	}

	return fields, order
}

// trackNumberFields expands the track position into its number and total edit fields.
func trackNumberFields(metatags audio.Metatags) (Field, Field) {
	trackNumber, trackTotal, totalEmbedded := trackNumberParts(metatags)

	trackNumberField := Field{
		Label:    TrackNumberLabel,
		Card:     ReleaseCard,
		Kind:     SingleValueKind,
		Property: TrackNumberProperty,
		Value:    trackNumber,
		Mask:     DigitsMask,
	}

	trackTotalField := Field{
		Label:         TrackTotalLabel,
		Card:          ReleaseCard,
		Kind:          SingleValueKind,
		Property:      trackTotalKey(metatags),
		Value:         trackTotal,
		Mask:          DigitsMask,
		TotalEmbedded: totalEmbedded,
	}

	return trackNumberField, trackTotalField
}

// displayValue returns the value the field's display row renders and its edit input is seeded with.
func (field tagField) displayValue(metatags audio.Metatags) string {
	switch field.Kind {
	case MultiValueKind:
		return joinedValues(metatags[field.Property])
	case DateKind:
		if value := firstNonEmptyValue(metatags[DateProperty]); value != "" {
			return value
		}

		return firstNonEmptyValue(metatags[YearProperty])
	default:
		return firstNonEmptyValue(metatags[field.Property])
	}
}

// editMask returns the character set the field's edit input takes.
func (field tagField) editMask() Mask {
	if field.Kind == DateKind {
		return DateMask
	}

	return FreeTextMask
}

// DateTargetProperty returns the property a date value is written to.
func DateTargetProperty(value string) string {
	if len(value) == yearDigits && isDigits(value) {
		return YearProperty
	}

	return DateProperty
}

// SingleValue trims an edited field into its single property value. An empty field removes the property.
func SingleValue(value string) []string {
	trimmedValue := strings.TrimSpace(value)
	if trimmedValue == "" {
		return nil
	}

	return []string{trimmedValue}
}

// SplitValues splits a field with many values on the input separator. An empty field removes the property.
func SplitValues(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, multiValueSeparator)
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

// PropertyChanges converts changed field values into property changes keyed by property. Only fields present in
// fieldValues are treated as changed.
func PropertyChanges(baseMetatags audio.Metatags, fieldValues map[FieldKey]string) map[string][]string {
	currentFields, order := EditableFields(baseMetatags)
	propertyChanges := make(map[string][]string)

	for _, fieldKey := range order {
		if fieldKey == TrackNumberFieldKey || fieldKey == TrackTotalFieldKey {
			continue
		}

		value, changed := fieldValues[fieldKey]
		if !changed {
			continue
		}

		field := currentFields[fieldKey]
		if fieldKey == DateFieldKey {
			addDateChange(propertyChanges, baseMetatags, field, value)
			continue
		}

		writtenValue := field.Mask.Format(value)
		if field.Kind == MultiValueKind {
			propertyChanges[field.Property] = SplitValues(writtenValue)
			continue
		}

		propertyChanges[field.Property] = SingleValue(writtenValue)
	}

	numberValue, numberChanged := fieldValues[TrackNumberFieldKey]
	totalValue, totalChanged := fieldValues[TrackTotalFieldKey]
	if !numberChanged && !totalChanged {
		return propertyChanges
	}

	numberField := currentFields[TrackNumberFieldKey]
	totalField := currentFields[TrackTotalFieldKey]
	if !numberChanged {
		numberValue = numberField.Value
	}
	if !totalChanged {
		totalValue = totalField.Value
	}

	writtenNumber := SingleValue(DigitsMask.Format(numberValue))
	writtenTotal := SingleValue(DigitsMask.Format(totalValue))
	if totalField.TotalEmbedded {
		propertyChanges[TrackNumberProperty] = writtenNumber
		propertyChanges[totalField.Property] = writtenTotal

		return propertyChanges
	}

	if numberChanged {
		propertyChanges[TrackNumberProperty] = writtenNumber
	}
	if totalChanged {
		propertyChanges[totalField.Property] = writtenTotal
	}

	return propertyChanges
}

// addDateChange writes value to the property the date shape selects and clears the other date property when present.
func addDateChange(propertyChanges map[string][]string, baseMetatags audio.Metatags, field Field, value string) {
	writtenValue := field.Mask.Format(strings.TrimSpace(value))
	if writtenValue == "" {
		clearProperty(propertyChanges, baseMetatags, DateProperty)
		clearProperty(propertyChanges, baseMetatags, YearProperty)

		return
	}

	targetProperty := DateTargetProperty(writtenValue)
	propertyChanges[targetProperty] = SingleValue(writtenValue)

	otherProperty := DateProperty
	if targetProperty == DateProperty {
		otherProperty = YearProperty
	}

	clearProperty(propertyChanges, baseMetatags, otherProperty)
}

// clearProperty queues a property removal only when the base metatags carry it.
func clearProperty(propertyChanges map[string][]string, baseMetatags audio.Metatags, property string) {
	if _, exists := baseMetatags[property]; exists {
		propertyChanges[property] = nil
	}
}
