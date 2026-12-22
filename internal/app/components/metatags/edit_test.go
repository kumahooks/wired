package metatags

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/audio"
	"wired/internal/core/metatagfields"
	"wired/internal/core/testutil"
)

// openTestModel returns a model showing the sample metatags.
func openTestModel(t *testing.T) *Model {
	t.Helper()

	model := newTestModel(t)
	model.Open(testTrackPath, sampleMetatags())

	return model
}

// startEditing enters edit mode and asserts the card reached it.
func startEditing(t *testing.T, model *Model) {
	t.Helper()

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.IsType(t, action.ActionCommand{}, returnedAction, "entering edit mode returns the focused input's command")
	require.True(t, model.IsEditing())
}

// pressTab moves the focus forward.
func pressTab(model *Model) action.Action {
	return model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyTab})
}

// pressShiftTab moves the focus backward.
func pressShiftTab(model *Model) action.Action {
	return model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
}

// setInputValue replaces a field's input value.
func setInputValue(model *Model, key metatagfields.FieldKey, value string) {
	editInput := model.editInputs[key]
	editInput.input.SetValue(value)

	model.editInputs[key] = editInput
}

// setFocus moves both focus cursors into the given state.
func setFocus(model *Model, focusedField metatagfields.FieldKey, cursorPosition int) {
	model.focusedField = focusedField
	model.cursorPosition = cursorPosition
	model.syncInputFocus()
}

// audioMetatagsWithYearOnly builds a tag set whose release date only carries YEAR.
func audioMetatagsWithYearOnly() audio.Metatags {
	return audio.Metatags{
		"TITLE": {"Year only"},
		"YEAR":  {"1992"},
	}
}

// typeDigits sends one key press per character of digits.
func typeDigits(model *Model, digits string) {
	for _, digit := range digits {
		model.HandleMessage(tea.KeyPressMsg{Code: digit, Text: string(digit)})
	}
}

func assertValidationFailedAction(t *testing.T, returnedAction action.Action, wantMessages []string) {
	t.Helper()

	validationFailedAction, ok := returnedAction.(action.MetatagsValidationFailedAction)
	require.True(t, ok, "returned action = %T, want action.MetatagsValidationFailedAction", returnedAction)
	assert.Equal(t, wantMessages, validationFailedAction.Messages)
	require.NotNil(t, validationFailedAction.Command, "a rejected save must keep the focus command")
}

func TestOpenStartsInDisplayMode(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)

	assert.False(t, model.IsEditing())
	assert.Equal(t, displayMode, model.mode)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
	assert.Equal(t, testTrackPath, model.TrackPath())
	assert.Equal(t, editButtonLabel, model.currentButton().label)
}

func TestDisplayExposesEditAndMusicBrainzButtons(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)

	require.Len(t, model.visibleButtons(), 2)
	assert.Equal(t, editButtonLabel, model.visibleButtons()[0].label)
	assert.Equal(t, musicBrainzButtonLabel, model.visibleButtons()[1].label)

	rendered := testutil.StripANSI(model.Render(80, 40))
	assert.Contains(t, rendered, editButtonLabel)
	assert.Contains(t, rendered, musicBrainzButtonLabel)
}

func TestDisplayFocusWrapsBetweenButtons(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)

	model.HandleMessage(tea.KeyPressMsg{Code: 'l', Text: "l"})
	assert.Equal(t, musicBrainzMetatagsAction, model.currentButton().action)

	model.HandleMessage(tea.KeyPressMsg{Code: 'l', Text: "l"})
	assert.Equal(t, editMetatagsAction, model.currentButton().action)

	model.HandleMessage(tea.KeyPressMsg{Code: 'h', Text: "h"})
	assert.Equal(t, musicBrainzMetatagsAction, model.currentButton().action)
}

func TestSelectingMusicBrainzButtonEmitsAction(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	model.HandleMessage(tea.KeyPressMsg{Code: 'l', Text: "l"})

	gotAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MusicBrainzMetatagsAction{}, gotAction)
}

func TestSelectEditStartsEditingTheFirstField(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	require.Len(t, model.editInputs, 10)
	require.Len(t, model.editOrder, 10)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, metatagfields.TitleFieldKey, model.focusedField)
	assert.True(t, model.editInputs[metatagfields.TitleFieldKey].input.Focused(), "the first input must start focused")

	for _, key := range model.editOrder[1:] {
		assert.False(t, model.editInputs[key].input.Focused(), "input %s must start blurred", key)
	}
}

func TestTabCyclesTheFocusRingAndWraps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		startField  metatagfields.FieldKey
		startButton int
		forward     bool
		wantField   metatagfields.FieldKey
		wantButton  int
	}{
		{
			name:        "first field to second field",
			startField:  metatagfields.TitleFieldKey,
			startButton: 0,
			forward:     true,
			wantField:   metatagfields.AlbumFieldKey,
			wantButton:  0,
		},
		{
			name:        "last field to save",
			startField:  metatagfields.GenreFieldKey,
			startButton: 0,
			forward:     true,
			wantField:   metatagfields.NoFieldKey,
			wantButton:  0,
		},
		{
			name:        "save to cancel",
			startField:  metatagfields.NoFieldKey,
			startButton: 0,
			forward:     true,
			wantField:   metatagfields.NoFieldKey,
			wantButton:  1,
		},
		{
			name:        "cancel moves to the first field",
			startField:  metatagfields.NoFieldKey,
			startButton: 1,
			forward:     true,
			wantField:   metatagfields.TitleFieldKey,
			wantButton:  1,
		},
		{
			name:        "first field wraps back to cancel",
			startField:  metatagfields.TitleFieldKey,
			startButton: 0,
			forward:     false,
			wantField:   metatagfields.NoFieldKey,
			wantButton:  1,
		},
		{
			name:        "cancel moves back to save",
			startField:  metatagfields.NoFieldKey,
			startButton: 1,
			forward:     false,
			wantField:   metatagfields.NoFieldKey,
			wantButton:  0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := openTestModel(t)
			startEditing(t, model)
			setFocus(model, test.startField, test.startButton)

			if test.forward {
				pressTab(model)
			} else {
				pressShiftTab(model)
			}

			assert.Equal(t, test.wantField, model.focusedField)
			assert.Equal(t, test.wantButton, model.cursorPosition)

			for key, editInput := range model.editInputs {
				assert.Equal(
					t,
					test.wantField == key,
					editInput.input.Focused(),
					"input %s focus state",
					key,
				)
			}
		})
	}
}

func TestTypingUpdatesTheFocusedInput(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	model.HandleMessage(tea.KeyPressMsg{Code: 'Z', Text: "Z"})

	assert.Equal(t, "XtalZ", model.editInputs[metatagfields.TitleFieldKey].input.Value())
}

func TestLeftAndRightMoveTheTextCursorInsideAnInput(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyLeft})
	model.HandleMessage(tea.KeyPressMsg{Code: 'Z', Text: "Z"})

	assert.Equal(t, "XtaZl", model.editInputs[metatagfields.TitleFieldKey].input.Value())
}

func TestEscapeCancelsEditingAndRestoresTheRows(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.TitleFieldKey, "discarded")

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.False(t, model.IsEditing())
	assert.Equal(t, displayMode, model.mode)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
	require.Len(t, model.trackRows, 5)
	assert.Equal(t, "Xtal", model.trackRows[0].Value)
}

func TestCancelButtonCancelsEditing(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.TitleFieldKey, "discarded")
	setFocus(model, metatagfields.NoFieldKey, 1)

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.False(t, model.IsEditing())
	assert.Equal(t, "Xtal", model.trackRows[0].Value)
}

func TestSaveKeepsEditingUntilTheRootConfirms(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.TitleFieldKey, "Edited")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.TitleProperty: {"Edited"}},
	}, returnedAction)
	assert.True(t, model.IsEditing(), "the root owns leaving edit mode once the write lands")
}

func TestSaveWithoutChangesLeavesEditModeWithoutAnAction(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.NoAction{}, returnedAction)
	assert.False(t, model.IsEditing())
}

func TestSaveSplitsMultiValueFieldsOnTheSeparator(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.GenreFieldKey, "ambient; techno ; ")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.GenreProperty: {"ambient", "techno"}},
	}, returnedAction)
}

func TestSaveWritesSingleValueFieldsOnce(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{"TITLE": {"First", "Second"}})
	startEditing(t, model)

	require.Equal(
		t,
		"First",
		model.editInputs[metatagfields.TitleFieldKey].input.Value(),
		"single-value fields seed from the first value",
	)
	setInputValue(model, metatagfields.TitleFieldKey, "Edited; Kept")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.TitleProperty: {"Edited; Kept"}},
	}, returnedAction)
}

func TestSaveClearsEmptyFields(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.TitleFieldKey, "")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.TitleProperty: nil},
	}, returnedAction)
}

func TestSaveWritesTheTrackNumberAndTotalIndependently(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		number      string
		total       string
		wantChanges map[string][]string
	}{
		{
			name:        "number only",
			number:      "3",
			total:       "13",
			wantChanges: map[string][]string{metatagfields.TrackNumberProperty: {"3"}},
		},
		{
			name:        "total only",
			number:      "1",
			total:       "12",
			wantChanges: map[string][]string{metatagfields.TrackTotalProperty: {"12"}},
		},
		{
			name:   "number and total",
			number: "3",
			total:  "12",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: {"3"},
				metatagfields.TrackTotalProperty:  {"12"},
			},
		},
		{
			name:        "empty number clears it",
			number:      "",
			total:       "13",
			wantChanges: map[string][]string{metatagfields.TrackNumberProperty: nil},
		},
		{
			name:   "empty number and total clear both",
			number: "",
			total:  "",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: nil,
				metatagfields.TrackTotalProperty:  nil,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := openTestModel(t)
			startEditing(t, model)
			setInputValue(model, metatagfields.TrackNumberFieldKey, test.number)
			setInputValue(model, metatagfields.TrackTotalFieldKey, test.total)
			setFocus(model, metatagfields.NoFieldKey, 0)

			returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

			assert.Equal(t, action.MetatagsSaveAction{
				TrackPath: testTrackPath,
				Changes:   test.wantChanges,
			}, returnedAction)
		})
	}
}

func TestSaveWritesTheTrackTotalWhenTheNumberIsMissing(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{metatagfields.TrackTotalProperty: {"13"}})
	startEditing(t, model)
	setInputValue(model, metatagfields.TrackTotalFieldKey, "14")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.TrackTotalProperty: {"14"}},
	}, returnedAction)
}

func TestSaveFixesAnEmbeddedTrackTotal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		number      string
		total       string
		wantChanges map[string][]string
	}{
		{
			name:   "number only splits the embedded total",
			number: "2",
			total:  "30",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: {"2"},
				metatagfields.TrackTotalProperty:  {"30"},
			},
		},
		{
			name:   "total only splits the embedded total",
			number: "1",
			total:  "12",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: {"1"},
				metatagfields.TrackTotalProperty:  {"12"},
			},
		},
		{
			name:   "both split the embedded total",
			number: "2",
			total:  "12",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: {"2"},
				metatagfields.TrackTotalProperty:  {"12"},
			},
		},
		{
			name:   "clearing the total splits the number",
			number: "1",
			total:  "",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: {"1"},
				metatagfields.TrackTotalProperty:  nil,
			},
		},
		{
			name:   "clearing the number keeps the total",
			number: "",
			total:  "30",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: nil,
				metatagfields.TrackTotalProperty:  {"30"},
			},
		},
		{
			name:   "clearing both removes them",
			number: "",
			total:  "",
			wantChanges: map[string][]string{
				metatagfields.TrackNumberProperty: nil,
				metatagfields.TrackTotalProperty:  nil,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestModel(t)
			model.Open(testTrackPath, audio.Metatags{"TRACKNUMBER": {"1/30"}})
			startEditing(t, model)

			setInputValue(model, metatagfields.TrackNumberFieldKey, test.number)
			setInputValue(model, metatagfields.TrackTotalFieldKey, test.total)
			setFocus(model, metatagfields.NoFieldKey, 0)

			returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

			assert.Equal(t, action.MetatagsSaveAction{
				TrackPath: testTrackPath,
				Changes:   test.wantChanges,
			}, returnedAction)
		})
	}
}

func TestSaveFixesAnEmbeddedTrackTotalWhenAnotherFieldChanges(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{"TRACKNUMBER": {"1/30"}})
	startEditing(t, model)
	setInputValue(model, metatagfields.TitleFieldKey, "Edited")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			metatagfields.TitleProperty:       {"Edited"},
			metatagfields.TrackNumberProperty: {"1"},
			metatagfields.TrackTotalProperty:  {"30"},
		},
	}, returnedAction)
}

func TestSaveWithoutChangesLeavesAnEmbeddedTrackTotalAlone(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{"TRACKNUMBER": {"1/30"}})
	startEditing(t, model)
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.NoAction{}, returnedAction)
	assert.False(t, model.IsEditing())
}

func TestTheTrackNumberInputTakesDigitsOnly(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, metatagfields.TrackNumberFieldKey, 0)

	model.HandleMessage(tea.KeyPressMsg{Code: 'a', Text: "a"})
	model.HandleMessage(tea.KeyPressMsg{Code: '/', Text: "/"})
	assert.Equal(t, "1", model.editInputs[metatagfields.TrackNumberFieldKey].input.Value())

	model.HandleMessage(tea.KeyPressMsg{Code: '2', Text: "2"})
	assert.Equal(t, "12", model.editInputs[metatagfields.TrackNumberFieldKey].input.Value())
}

func TestTheDateInputInsertsSeparatorsWhileTyping(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, metatagfields.DateFieldKey, 0)
	setInputValue(model, metatagfields.DateFieldKey, "")

	typeDigits(model, "1992")
	assert.Equal(t, "1992", model.editInputs[metatagfields.DateFieldKey].input.Value())

	model.HandleMessage(tea.KeyPressMsg{Code: '-', Text: "-"})
	assert.Equal(
		t,
		"1992",
		model.editInputs[metatagfields.DateFieldKey].input.Value(),
		"the separators are inserted automatically",
	)

	typeDigits(model, "02")
	assert.Equal(t, "1992-02", model.editInputs[metatagfields.DateFieldKey].input.Value())

	typeDigits(model, "12")
	assert.Equal(t, "1992-02-12", model.editInputs[metatagfields.DateFieldKey].input.Value())
}

func TestTheInputKeepsTheWholeValueVisibleAfterGrowth(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, metatagfields.TitleFieldKey, 0)

	model.HandleMessage(tea.KeyPressMsg{Code: 'Z', Text: "Z"})

	assert.Contains(
		t,
		testutil.StripANSI(model.editInputs[metatagfields.TitleFieldKey].input.View()),
		model.editInputs[metatagfields.TitleFieldKey].input.Value(),
	)
}

func TestTheInputKeepsALongValueVisibleWhenItIsTheWidestContent(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	longValue := strings.Repeat("a", 60)
	model.Open(testTrackPath, audio.Metatags{"TITLE": {longValue}})
	startEditing(t, model)

	titleInput := model.editInputs[metatagfields.TitleFieldKey].input
	assert.Contains(t, testutil.StripANSI(titleInput.View()), longValue)
	assert.Equal(t, maxMetatagsCardWidth+frameOverhead, lipgloss.Width(model.Render(120, 40)))
}

func TestTheDateInputKeepsTheWholeValueVisibleWhenASeparatorAppears(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, metatagfields.DateFieldKey, 0)
	setInputValue(model, metatagfields.DateFieldKey, "")
	model.syncInputWidth()

	typeDigits(model, "19920")

	assert.Equal(t, "1992-0", model.editInputs[metatagfields.DateFieldKey].input.Value())
	assert.Contains(t, testutil.StripANSI(model.editInputs[metatagfields.DateFieldKey].input.View()), "1992-0")
}

func TestEditModeKeepsANonCanonicalSeedUntilTheFieldIsEdited(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{
		"TITLE": {"Timed date"},
		"DATE":  {"1992-02-12T00:00:00"},
	})
	startEditing(t, model)

	assert.Equal(
		t,
		"1992-02-12T00:00:00",
		model.editInputs[metatagfields.DateFieldKey].input.Value(),
		"opening edit mode must not rewrite the seed",
	)

	setFocus(model, metatagfields.DateFieldKey, 0)
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyLeft})
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyRight})
	assert.Equal(
		t,
		"1992-02-12T00:00:00",
		model.editInputs[metatagfields.DateFieldKey].input.Value(),
		"moving the cursor must not rewrite the seed",
	)

	setInputValue(model, metatagfields.TitleFieldKey, "Edited")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.TitleProperty: {"Edited"}},
	}, returnedAction)
}

func TestPastingIntoAMaskedInputDropsTheInvalidCharacters(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, metatagfields.TrackNumberFieldKey, 0)
	setInputValue(model, metatagfields.TrackNumberFieldKey, "")

	model.HandleMessage(tea.PasteMsg{Content: "12a3"})

	assert.Equal(t, "123", model.editInputs[metatagfields.TrackNumberFieldKey].input.Value())
}

func TestSaveRejectsAnInvalidDateAndKeepsEditing(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.DateFieldKey, "1992-13-01")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assertValidationFailedAction(t, returnedAction, []string{metatagfields.DateValidationText})
	assert.True(t, model.IsEditing(), "a rejected save must keep the draft")
	assert.Equal(t, "1992-13-01", model.editInputs[metatagfields.DateFieldKey].input.Value())
	assert.Equal(t, metatagfields.DateFieldKey, model.focusedField, "the first invalid field takes the focus")
}

func TestSaveRejectsATrackNumberWithNonDigits(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.TrackNumberFieldKey, "1a")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assertValidationFailedAction(t, returnedAction, []string{"the track number only takes digits x_x"})
	assert.True(t, model.IsEditing())
}

func TestSaveUpgradesAYearToADate(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audioMetatagsWithYearOnly())
	startEditing(t, model)
	setInputValue(model, metatagfields.DateFieldKey, "1992-02-12")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			metatagfields.DateProperty: {"1992-02-12"},
			metatagfields.YearProperty: nil,
		},
	}, returnedAction)
}

func TestSaveDowngradesADateToAYear(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.DateFieldKey, "1992")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			metatagfields.YearProperty: {"1992"},
			metatagfields.DateProperty: nil,
		},
	}, returnedAction)
}

func TestSaveClearsTheDateAndTheYear(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{
		"TITLE": {"Both dates"},
		"DATE":  {"1992-02-12"},
		"YEAR":  {"1992"},
	})
	startEditing(t, model)
	setInputValue(model, metatagfields.DateFieldKey, "")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			metatagfields.DateProperty: nil,
			metatagfields.YearProperty: nil,
		},
	}, returnedAction)
}

func TestSaveReportsEveryInvalidField(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.TrackNumberFieldKey, "1a")
	setInputValue(model, metatagfields.DateFieldKey, "1992-13")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assertValidationFailedAction(
		t,
		returnedAction,
		[]string{"the track number only takes digits x_x", metatagfields.DateValidationText},
	)
}

func TestSaveDoesNotBlockOnInvalidValuesTheUserDidNotChange(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.Metatags{
		"TITLE": {"Broken date"},
		"DATE":  {"not-a-date"},
	})
	startEditing(t, model)
	setInputValue(model, metatagfields.TitleFieldKey, "Edited")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.TitleProperty: {"Edited"}},
	}, returnedAction)
}

func TestSaveWritesADateWithDashes(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, metatagfields.DateFieldKey, "19920305")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.MetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{metatagfields.DateProperty: {"1992-03-05"}},
	}, returnedAction)
}

func TestSaveIgnoresADateRetypedWithTheSameDigits(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, metatagfields.DateFieldKey, 0)
	setInputValue(model, metatagfields.DateFieldKey, "")
	typeDigits(model, "19920212")
	setFocus(model, metatagfields.NoFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.NoAction{}, returnedAction)
	assert.False(t, model.IsEditing())
}

func TestDateSeedsFromTheYearProperty(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audioMetatagsWithYearOnly())

	startEditing(t, model)

	require.Len(t, model.editInputs, 10)
	require.Len(t, model.editOrder, 10)
	assert.Equal(t, metatagfields.DateProperty, model.editInputs[metatagfields.DateFieldKey].field.Property)
	assert.Equal(t, "1992", model.editInputs[metatagfields.DateFieldKey].field.Value)
}

func TestRenderEditMode(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	testutil.AssertSnapshot(t, "render_edit_mode", model.Render(80, 40))
}

func TestRenderEditModeShowsTheInputsAndButtons(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	rendered := testutil.StripANSI(model.Render(80, 40))

	assert.Contains(t, rendered, saveButtonLabel)
	assert.Contains(t, rendered, cancelButtonLabel)
	assert.Contains(t, rendered, "Xtal")
	assert.Contains(t, rendered, "Selected Ambient Works 85-92")
	assert.NotContains(t, rendered, musicBrainzButtonLabel)
}

func TestRenderEditModeFitsTheWindow(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	for _, windowSize := range []struct {
		width  int
		height int
	}{
		{80, 40},
		{80, 24},
		{80, 21},
		{metatagsCardWidth + frameOverhead, 40},
		{36, 6},
	} {
		rendered := testutil.StripANSI(model.Render(windowSize.width, windowSize.height))
		lines := strings.Split(rendered, "\n")

		assert.LessOrEqual(
			t,
			len(lines),
			max(windowSize.height, 0),
			"render at %dx%d overflows the window",
			windowSize.width,
			windowSize.height,
		)
		assert.True(
			t,
			strings.HasPrefix(lines[len(lines)-1], "╰"),
			"render at %dx%d clipped the card's bottom border:\n%s",
			windowSize.width,
			windowSize.height,
			rendered,
		)
	}
}
