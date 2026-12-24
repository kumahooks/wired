package musicbrainzapi

import (
	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
)

// Field is one changed tag field proposed by MusicBrainz.
type Field struct {
	Key      metatagfields.FieldKey // identifies the field.
	Card     metatagfields.Card     // the card the field renders in.
	Label    string                 // the field's display label.
	OldValue string                 // the track's current display value.
	NewValue string                 // the MusicBrainz proposed display value.
}

// Proposal is a MusicBrainz metadata proposal awaiting review for one track.
type Proposal struct {
	TrackPath string         // the file the proposal belongs to.
	Metatags  audio.Metatags // the track's tags when the lookup resolved.
	Metadata  TrackMetadata  // the resolved MusicBrainz metadata.
}

// HasChanges reports whether MusicBrainz would propose at least one accepted field change for the proposal's metatags.
func (proposal Proposal) HasChanges() bool {
	return len(Diffs(proposal.Metatags, proposal.Metadata)) > 0
}

// Diffs returns the tag fields whose MusicBrainz proposed value differs from the current value.
func Diffs(current audio.Metatags, metadata TrackMetadata) []Field {
	currentFields, order := metatagfields.EditableFields(current)
	proposedFields, _ := metatagfields.EditableFields(proposedMetatags(metadata))

	diffs := make([]Field, 0, len(order))
	for _, fieldKey := range order {
		currentField := currentFields[fieldKey]
		proposedField := proposedFields[fieldKey]
		if proposedField.Value == "" || proposedField.Value == currentField.Value {
			continue
		}

		if proposedField.ValidationMessage(proposedField.Mask.Format(proposedField.Value)) != "" {
			continue
		}

		diffs = append(diffs, Field{
			Key:      fieldKey,
			Card:     currentField.Card,
			Label:    currentField.Label,
			OldValue: currentField.Value,
			NewValue: proposedField.Value,
		})
	}

	return diffs
}

// proposedMetatags maps the resolved MusicBrainz metadata into tag properties, leaving absent values unset.
func proposedMetatags(metadata TrackMetadata) audio.Metatags {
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
