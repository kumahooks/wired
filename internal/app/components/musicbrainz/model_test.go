package musicbrainz

import (
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
	"wired/internal/core/musicbrainzapi"
	"wired/internal/core/testutil"
)

// testTrackPath is the file path the component tests open the card for.
const testTrackPath = "/music/test track.flac"

// newTestModel returns a MusicBrainz model with the default keymap.
func newTestModel(t *testing.T) *Model {
	t.Helper()

	return New(testutil.DefaultKeyMap(t))
}

// sampleMetatags returns a representative tag set for the component tests.
func sampleMetatags() audio.Metatags {
	return audio.Metatags{
		metatagfields.TitleProperty:       {"Xtal"},
		metatagfields.AlbumProperty:       {"Old Album"},
		metatagfields.ArtistProperty:      {"Aphex Twin"},
		metatagfields.AlbumArtistProperty: {"Old Artist"},
		metatagfields.ArtistsProperty:     {"Aphex Twin"},
		metatagfields.TrackNumberProperty: {"1"},
		metatagfields.TrackTotalProperty:  {"13"},
		metatagfields.DateProperty:        {"1992"},
		metatagfields.LabelProperty:       {"Old Label"},
		metatagfields.GenreProperty:       {"ambient"},
	}
}

// sampleMetadata returns MusicBrainz metadata that changes several fields of sampleMetatags.
func sampleMetadata() musicbrainzapi.TrackMetadata {
	return musicbrainzapi.TrackMetadata{
		Title:       "Xtal",
		Album:       "Selected Ambient Works 85-92",
		Artist:      "Aphex Twin",
		AlbumArtist: "Aphex Twin",
		Artists:     []string{"Aphex Twin", "Richard D. James"},
		TrackNumber: "1",
		TrackTotal:  "13",
		Date:        "1992-02-12",
		Label:       "Apollo",
		Genres:      []string{"ambient", "IDM"},
	}
}

// openReviewModel opens the model in loading mode and enters review with the sample metadata.
func openReviewModel(t *testing.T, metadata musicbrainzapi.TrackMetadata) *Model {
	t.Helper()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags(), musicbrainzapi.NewLookupProgress(3))
	require.Positive(t, model.OpenReview(metadata), "the sample metadata must produce at least one diff")

	return model
}

func TestNewSeedsDefaults(t *testing.T) {
	t.Parallel()

	keyMap := testutil.DefaultKeyMap(t)
	model := New(keyMap)

	assert.Equal(t, keyMap, model.keyMap)
	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
	assert.Equal(t, inactiveMode, model.mode)
	assert.Zero(t, model.cursorPosition)

	wantStyle := newStyle(testutil.DefaultTheme())
	assert.Equal(t, wantStyle, model.style)
	assert.Equal(t, wantStyle.muted, model.spinner.Style)
}

func TestApplyThemeRebuildsStyle(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	customTheme := testutil.CustomTheme()

	model.ApplyTheme(customTheme)

	wantStyle := newStyle(customTheme)
	assert.Equal(t, wantStyle, model.style)
	assert.Equal(t, wantStyle.muted, model.spinner.Style)
}

func TestApplyKeyMapStoresKeyMap(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	replacementKeyMap := testutil.DefaultKeyMap(t)

	model.ApplyKeyMap(replacementKeyMap)

	assert.Equal(t, replacementKeyMap, model.keyMap)
}

func TestOpenClonesMetatags(t *testing.T) {
	t.Parallel()

	metatags := sampleMetatags()
	model := newTestModel(t)

	model.Open(testTrackPath, metatags, musicbrainzapi.NewLookupProgress(3))

	metatags[metatagfields.TitleProperty][0] = "Mutated"
	assert.Equal(t, []string{"Xtal"}, model.metatags[metatagfields.TitleProperty])
}

func TestOpenEntersLoadingWithProgress(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	progress := musicbrainzapi.NewLookupProgress(5)
	progress.SetAttempt(3)

	model.Open(testTrackPath, sampleMetatags(), progress)

	assert.Equal(t, testTrackPath, model.TrackPath())
	assert.Equal(t, loadingMode, model.mode)
	assert.Equal(t, 3, model.attempt)
	assert.Equal(t, 10, model.totalAttempts)
}

func TestOpenToleratesNilProgress(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	require.NotPanics(t, func() {
		model.Open(testTrackPath, sampleMetatags(), nil)
	})
	assert.Equal(t, loadingMode, model.mode)
	assert.Zero(t, model.attempt)
	assert.Zero(t, model.totalAttempts)
}

func TestOpenReviewBuildsDiffs(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags(), musicbrainzapi.NewLookupProgress(3))

	diffCount := model.OpenReview(sampleMetadata())

	assert.Equal(t, 6, diffCount)
	assert.Equal(t, reviewMode, model.mode)
	assert.Len(t, model.diffs, diffCount)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
}

func TestOpenReviewWithoutChangesReturnsZero(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags(), musicbrainzapi.NewLookupProgress(3))

	diffCount := model.OpenReview(musicbrainzapi.TrackMetadata{
		Title:  "Xtal",
		Album:  "Old Album",
		Artist: "Aphex Twin",
	})

	assert.Zero(t, diffCount)
	assert.NotEqual(t, reviewMode, model.mode)
	assert.Empty(t, model.diffs)
}

func TestOpenClearsStaleReviewState(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	model.moveReviewFocus(1)
	model.toggleDiff(model.focusedField)

	model.Open(testTrackPath, sampleMetatags(), musicbrainzapi.NewLookupProgress(3))

	assert.Equal(t, loadingMode, model.mode)
	assert.Empty(t, model.diffs)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
}

func TestResetClearsAllState(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	model.moveReviewFocus(1)
	model.toggleDiff(model.focusedField)

	model.Reset()

	assert.Empty(t, model.trackPath)
	assert.Nil(t, model.metatags)
	assert.Nil(t, model.lookupProgress)
	assert.Zero(t, model.attempt)
	assert.Zero(t, model.totalAttempts)
	assert.Equal(t, inactiveMode, model.mode)
	assert.Empty(t, model.diffs)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
}

func TestTrackPath(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags(), nil)

	assert.Equal(t, testTrackPath, model.TrackPath())
}

func TestHandleMessageNonKeyIgnored(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	gotAction := model.HandleMessage(tea.WindowSizeMsg{})

	assert.Equal(t, action.NoAction{}, gotAction)
}

func TestUpdateSpinner(t *testing.T) {
	t.Parallel()

	t.Run("ignores tick while inactive", func(t *testing.T) {
		t.Parallel()

		model := newTestModel(t)
		tick := model.spinner.Tick().(spinner.TickMsg)

		assert.Nil(t, model.UpdateSpinner(tick))
	})

	t.Run("advances and syncs progress while loading", func(t *testing.T) {
		t.Parallel()

		model := newTestModel(t)
		progress := musicbrainzapi.NewLookupProgress(4)
		model.Open(testTrackPath, sampleMetatags(), progress)
		beforeFrame := model.spinner.View()
		progress.SetAttempt(2)

		command := model.UpdateSpinner(model.spinner.Tick().(spinner.TickMsg))

		require.NotNil(t, command)
		assert.NotEqual(t, beforeFrame, model.spinner.View())
		assert.Equal(t, 2, model.attempt)
		assert.Equal(t, 8, model.totalAttempts)
	})
}

func TestStartSpinnerTickReturnsCommand(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	assert.NotNil(t, model.StartSpinnerTick())
}

func TestHandleLoadingKeyPress(t *testing.T) {
	t.Parallel()

	t.Run("escape cancels loading", func(t *testing.T) {
		t.Parallel()

		model := newTestModel(t)
		model.Open(testTrackPath, sampleMetatags(), nil)

		gotAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEscape})

		assert.Equal(t, action.MusicBrainzMetatagsCancelAction{}, gotAction)
	})

	t.Run("other keys are ignored", func(t *testing.T) {
		t.Parallel()

		model := newTestModel(t)
		model.Open(testTrackPath, sampleMetatags(), nil)

		gotAction := model.HandleMessage(tea.KeyPressMsg{Code: 'j', Text: "j"})

		assert.Equal(t, action.NoAction{}, gotAction)
	})
}

func TestHandleReviewKeyPressEscCancels(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	gotAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.Equal(t, action.MusicBrainzMetatagsCancelAction{}, gotAction)
}

func TestHandleInactiveKeyPressIsNoOp(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	gotAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.Equal(t, action.NoAction{}, gotAction)
}

func TestOpenProposalSeedsTrackAndEntersReview(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	metatags := sampleMetatags()

	diffCount := model.OpenProposal(musicbrainzapi.Proposal{
		TrackPath: testTrackPath,
		Metatags:  metatags,
		Metadata:  sampleMetadata(),
	})

	assert.Positive(t, diffCount)
	assert.Equal(t, testTrackPath, model.TrackPath())
	assert.Equal(t, reviewMode, model.mode)
	assert.Nil(t, model.lookupProgress)

	metatags[metatagfields.TitleProperty][0] = "Mutated"
	assert.Equal(t, []string{"Xtal"}, model.metatags[metatagfields.TitleProperty])
}
