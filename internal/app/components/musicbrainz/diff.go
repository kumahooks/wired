package musicbrainz

import (
	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
	"wired/internal/core/musicbrainzapi"
)

// buildDiffs returns the tag fields whose MusicBrainz proposed value differs from the current value.
func buildDiffs(current audio.Metatags, metadata musicbrainzapi.TrackMetadata) []diffField {
	fields := musicbrainzapi.Diffs(current, metadata)
	diffs := make([]diffField, 0, len(fields))
	for _, field := range fields {
		diffs = append(diffs, diffField{
			field:    field,
			accepted: true,
		})
	}

	return diffs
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

		acceptedValues[diff.field.Key] = diff.field.NewValue
	}

	return metatagfields.PropertyChanges(model.metatags, acceptedValues)
}
