package musicbrainz

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
	"wired/internal/core/musicbrainzapi"
)

func TestPropertyChangesUsesOnlyAcceptedDiffs(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	require.Equal(t, 6, len(model.diffs))

	model.toggleDiff(metatagfields.AlbumFieldKey)
	changes := model.propertyChanges()

	assert.NotContains(t, changes, metatagfields.AlbumProperty)
	assert.Equal(t, []string{"Aphex Twin"}, changes[metatagfields.AlbumArtistProperty])
	assert.Equal(t, []string{"Aphex Twin", "Richard D. James"}, changes[metatagfields.ArtistsProperty])
	assert.Equal(t, []string{"1992-02-12"}, changes[metatagfields.DateProperty])
	assert.Equal(t, []string{"Apollo"}, changes[metatagfields.LabelProperty])
	assert.Equal(t, []string{"ambient", "IDM"}, changes[metatagfields.GenreProperty])
}

func TestPropertyChangesHandlesYearOnlyDate(t *testing.T) {
	t.Parallel()

	metatags := audio.Metatags{
		metatagfields.TitleProperty: {"Xtal"},
		metatagfields.DateProperty:  {"1992-02-12"},
	}
	metadata := musicbrainzapi.TrackMetadata{
		Title: "Xtal",
		Date:  "1992",
	}

	model := newTestModel(t)
	model.Open(testTrackPath, metatags, nil)
	require.Equal(t, 1, model.OpenReview(metadata))

	changes := model.propertyChanges()

	assert.Equal(t, []string{"1992"}, changes[metatagfields.YearProperty])
	assert.Contains(t, changes, metatagfields.DateProperty)
	assert.Nil(t, changes[metatagfields.DateProperty])
}

func TestApplyReviewEmitsConfirmDialogWithSaveAction(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	model.toggleDiff(metatagfields.LabelFieldKey)
	wantChanges := model.propertyChanges()

	gotAction := model.applyReview()

	confirmDialogAction, ok := gotAction.(action.OpenConfirmDialogAction)
	require.True(t, ok, "returned action = %T, want action.OpenConfirmDialogAction", gotAction)
	assert.Equal(t, applyDialogText, confirmDialogAction.Text)
	assert.Equal(t, applyDialogConfirmLabel, confirmDialogAction.ConfirmLabel)
	assert.Equal(t, applyDialogCancelLabel, confirmDialogAction.CancelLabel)

	saveAction, ok := confirmDialogAction.ConfirmAction.(action.MetatagsSaveAction)
	require.True(t, ok, "confirm action = %T, want action.MetatagsSaveAction", confirmDialogAction.ConfirmAction)
	assert.Equal(t, testTrackPath, saveAction.TrackPath)
	assert.Equal(t, wantChanges, saveAction.Changes)
	assert.NotContains(t, saveAction.Changes, metatagfields.LabelProperty)
}

func TestApplyReviewWithNoAcceptedChangesEmitsCancelAction(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	for _, diff := range model.diffs {
		model.toggleDiff(diff.field.Key)
	}

	gotAction := model.applyReview()

	assert.Equal(t, action.MusicBrainzMetatagsCancelAction{}, gotAction)
}

func TestActivateButton(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	assert.IsType(t, action.OpenConfirmDialogAction{}, model.activateButton(button{action: applyAction}))
	assert.Equal(t, action.MusicBrainzMetatagsCancelAction{}, model.activateButton(button{action: cancelAction}))
	assert.Equal(t, action.NoAction{}, model.activateButton(button{action: actionButton(99)}))
}
