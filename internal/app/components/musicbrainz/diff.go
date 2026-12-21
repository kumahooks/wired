package musicbrainz

import (
	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
	"wired/internal/core/musicbrainzapi"
)

// buildDiffs returns the tag fields whose MusicBrainz proposed value differs from the current value.
func buildDiffs(current audio.Metatags, metadata musicbrainzapi.TrackMetadata) []diffField {
	currentFields, order := metatagfields.EditableFields(current)
	proposedFields, _ := metatagfields.EditableFields(proposedMetatags(metadata))

	diffs := make([]diffField, 0, len(order))
	for _, fieldKey := range order {
		currentField := currentFields[fieldKey]
		proposedField := proposedFields[fieldKey]
		if proposedField.Value == "" || proposedField.Value == currentField.Value {
			continue
		}

		if proposedField.ValidationMessage(proposedField.Mask.Format(proposedField.Value)) != "" {
			continue
		}

		diffs = append(diffs, diffField{
			key:      fieldKey,
			card:     currentField.Card,
			label:    currentField.Label,
			oldValue: currentField.Value,
			newValue: proposedField.Value,
			accepted: true,
		})
	}

	return diffs
}

// proposedMetatags maps the resolved MusicBrainz metadata into tag properties, leaving absent values unset.
func proposedMetatags(metadata musicbrainzapi.TrackMetadata) audio.Metatags {
	proposed := make(audio.Metatags)

	setSingleProperty(proposed, metatagfields.TitleProperty, metadata.Title)
	setSingleProperty(proposed, metatagfields.AlbumProperty, metadata.Album)
	setSingleProperty(proposed, metatagfields.ArtistProperty, metadata.Artist)
	setSingleProperty(proposed, metatagfields.AlbumArtistProperty, metadata.AlbumArtist)
	setSingleProperty(proposed, metatagfields.TrackNumberProperty, metadata.TrackNumber)
	setSingleProperty(proposed, metatagfields.TrackTotalProperty, metadata.TrackTotal)
	setSingleProperty(proposed, metatagfields.DateProperty, metadata.Date)
	setSingleProperty(proposed, metatagfields.LabelProperty, metadata.Label)

	if len(metadata.Artists) > 0 {
		proposed[metatagfields.ArtistsProperty] = append([]string(nil), metadata.Artists...)
	}
	if len(metadata.Genres) > 0 {
		proposed[metatagfields.GenreProperty] = append([]string(nil), metadata.Genres...)
	}

	return proposed
}

// setSingleProperty writes value to property when it is not blank.
func setSingleProperty(metatags audio.Metatags, property string, value string) {
	propertyValues := metatagfields.SingleValue(value)
	if len(propertyValues) == 0 {
		return
	}

	metatags[property] = propertyValues
}

// toggleDiff flips the accepted state of the diff field with the given key.
func (model *Model) toggleDiff(fieldKey metatagfields.FieldKey) {
	position := model.reviewFieldPosition(fieldKey)
	if position < 0 {
		return
	}

	model.diffs[position].accepted = !model.diffs[position].accepted
}

// activateButton activates the button under the cursor.
func (model *Model) activateButton(selectedButton button) action.Action {
	switch selectedButton.action {
	case applyAction:
		return model.applyReview()
	case cancelAction:
		return action.MusicBrainzMetatagsCancelAction{}
	}

	return action.NoAction{}
}

// applyReview converts the accepted diff fields into property changes and asks for confirmation before saving.
func (model *Model) applyReview() action.Action {
	propertyChanges := model.propertyChanges()
	if len(propertyChanges) == 0 {
		return action.MusicBrainzMetatagsCancelAction{}
	}

	return action.OpenConfirmDialogAction{
		Text:         applyDialogText,
		ConfirmLabel: applyDialogConfirmLabel,
		CancelLabel:  applyDialogCancelLabel,
		ConfirmAction: action.MetatagsSaveAction{
			TrackPath: model.trackPath,
			Changes:   propertyChanges,
		},
	}
}

// propertyChanges builds the property changes for every accepted diff field.
func (model *Model) propertyChanges() map[string][]string {
	acceptedValues := make(map[metatagfields.FieldKey]string, len(model.diffs))
	for _, diff := range model.diffs {
		if !diff.accepted {
			continue
		}

		acceptedValues[diff.key] = diff.newValue
	}

	return metatagfields.PropertyChanges(model.metatags, acceptedValues)
}
