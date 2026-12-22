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

func TestBuildDiffsMapsEveryProposedField(t *testing.T) {
	t.Parallel()

	diffs := buildDiffs(audio.Metatags{}, sampleMetadata())

	require.Len(t, diffs, 10)
	wantOrder := []metatagfields.FieldKey{
		metatagfields.TitleFieldKey,
		metatagfields.AlbumFieldKey,
		metatagfields.ArtistFieldKey,
		metatagfields.AlbumArtistFieldKey,
		metatagfields.ArtistsFieldKey,
		metatagfields.TrackNumberFieldKey,
		metatagfields.TrackTotalFieldKey,
		metatagfields.DateFieldKey,
		metatagfields.LabelFieldKey,
		metatagfields.GenreFieldKey,
	}
	wantValues := map[metatagfields.FieldKey]string{
		metatagfields.TitleFieldKey:       "Xtal",
		metatagfields.AlbumFieldKey:       "Selected Ambient Works 85-92",
		metatagfields.ArtistFieldKey:      "Aphex Twin",
		metatagfields.AlbumArtistFieldKey: "Aphex Twin",
		metatagfields.ArtistsFieldKey:     "Aphex Twin; Richard D. James",
		metatagfields.TrackNumberFieldKey: "1",
		metatagfields.TrackTotalFieldKey:  "13",
		metatagfields.DateFieldKey:        "1992-02-12",
		metatagfields.LabelFieldKey:       "Apollo",
		metatagfields.GenreFieldKey:       "ambient; IDM",
	}
	wantCards := map[metatagfields.FieldKey]metatagfields.Card{
		metatagfields.TitleFieldKey:       metatagfields.TrackCard,
		metatagfields.AlbumFieldKey:       metatagfields.TrackCard,
		metatagfields.ArtistFieldKey:      metatagfields.TrackCard,
		metatagfields.AlbumArtistFieldKey: metatagfields.TrackCard,
		metatagfields.ArtistsFieldKey:     metatagfields.TrackCard,
		metatagfields.TrackNumberFieldKey: metatagfields.ReleaseCard,
		metatagfields.TrackTotalFieldKey:  metatagfields.ReleaseCard,
		metatagfields.DateFieldKey:        metatagfields.ReleaseCard,
		metatagfields.LabelFieldKey:       metatagfields.ReleaseCard,
		metatagfields.GenreFieldKey:       metatagfields.ReleaseCard,
	}

	for position, fieldKey := range wantOrder {
		diff := diffs[position]
		assert.Equal(t, fieldKey, diff.key)
		assert.Equal(t, wantCards[fieldKey], diff.card)
		assert.Equal(t, wantValues[fieldKey], diff.newValue)
		assert.Empty(t, diff.oldValue)
		assert.True(t, diff.accepted)
	}
}

func TestBuildDiffsSkipsBlankUnchangedAndInvalidValues(t *testing.T) {
	t.Parallel()

	current := audio.Metatags{
		metatagfields.TitleProperty:  {"Xtal"},
		metatagfields.AlbumProperty:  {"Same Album"},
		metatagfields.ArtistProperty: {"Aphex Twin"},
	}
	metadata := musicbrainzapi.TrackMetadata{
		Title:  "",
		Album:  "Same Album",
		Artist: "Different Artist",
		Date:   "1992-13-40",
		Label:  "   ",
		Genres: []string{"  "},
	}

	diffs := buildDiffs(current, metadata)

	require.Len(t, diffs, 1)
	assert.Equal(t, metatagfields.ArtistFieldKey, diffs[0].key)
	assert.Equal(t, "Aphex Twin", diffs[0].oldValue)
	assert.Equal(t, "Different Artist", diffs[0].newValue)
}

func TestProposedMetatagsCopiesArtistAndGenreSlices(t *testing.T) {
	t.Parallel()

	metadata := musicbrainzapi.TrackMetadata{
		Artists: []string{"Aphex Twin"},
		Genres:  []string{"ambient"},
	}

	proposed := proposedMetatags(metadata)
	metadata.Artists[0] = "Mutated Artist"
	metadata.Genres[0] = "Mutated Genre"

	assert.Equal(t, []string{"Aphex Twin"}, proposed[metatagfields.ArtistsProperty])
	assert.Equal(t, []string{"ambient"}, proposed[metatagfields.GenreProperty])
}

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
		model.toggleDiff(diff.key)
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
