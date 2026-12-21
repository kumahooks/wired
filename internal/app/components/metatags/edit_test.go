package metatags

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/audio"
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
func setInputValue(model *Model, key editFieldKey, value string) {
	editInput := model.editInputs[key]
	editInput.input.SetValue(value)

	model.editInputs[key] = editInput
}

// setFocus moves both focus cursors into the given state.
func setFocus(model *Model, focusedField editFieldKey, cursorPosition int) {
	model.focusedField = focusedField
	model.cursorPosition = cursorPosition
	model.syncInputFocus()
}

// audioFileMetatagsWithYearOnly builds a tag set whose release date only carries YEAR.
func audioFileMetatagsWithYearOnly() audio.FileMetatags {
	return audio.FileMetatags{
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

	validationFailedAction, ok := returnedAction.(action.FileMetatagsValidationFailedAction)
	require.True(t, ok, "returned action = %T, want action.FileMetatagsValidationFailedAction", returnedAction)
	assert.Equal(t, wantMessages, validationFailedAction.Messages)
	require.NotNil(t, validationFailedAction.Command, "a rejected save must keep the focus command")
}

func TestOpenStartsInDisplayMode(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)

	assert.False(t, model.IsEditing())
	assert.Equal(t, displayMode, model.mode)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, noEditFieldKey, model.focusedField)
	assert.Equal(t, testTrackPath, model.TrackPath())
	assert.Equal(t, editButtonLabel, model.currentButton().label)
}

func TestSelectEditStartsEditingTheFirstField(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	require.Len(t, model.editInputs, 10)
	require.Len(t, model.editOrder, 10)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, titleFieldKey, model.focusedField)
	assert.True(t, model.editInputs[titleFieldKey].input.Focused(), "the first input must start focused")

	for _, key := range model.editOrder[1:] {
		assert.False(t, model.editInputs[key].input.Focused(), "input %s must start blurred", key)
	}
}

func TestTabCyclesTheFocusRingAndWraps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		startField  editFieldKey
		startButton int
		forward     bool
		wantField   editFieldKey
		wantButton  int
	}{
		{
			name:        "first field to second field",
			startField:  titleFieldKey,
			startButton: 0,
			forward:     true,
			wantField:   albumFieldKey,
			wantButton:  0,
		},
		{
			name:        "last field to save",
			startField:  genreFieldKey,
			startButton: 0,
			forward:     true,
			wantField:   noEditFieldKey,
			wantButton:  0,
		},
		{
			name:        "save to cancel",
			startField:  noEditFieldKey,
			startButton: 0,
			forward:     true,
			wantField:   noEditFieldKey,
			wantButton:  1,
		},
		{
			name:        "cancel moves to the first field",
			startField:  noEditFieldKey,
			startButton: 1,
			forward:     true,
			wantField:   titleFieldKey,
			wantButton:  1,
		},
		{
			name:        "first field wraps back to cancel",
			startField:  titleFieldKey,
			startButton: 0,
			forward:     false,
			wantField:   noEditFieldKey,
			wantButton:  1,
		},
		{
			name:        "cancel moves back to save",
			startField:  noEditFieldKey,
			startButton: 1,
			forward:     false,
			wantField:   noEditFieldKey,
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

	assert.Equal(t, "XtalZ", model.editInputs[titleFieldKey].input.Value())
}

func TestLeftAndRightMoveTheTextCursorInsideAnInput(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyLeft})
	model.HandleMessage(tea.KeyPressMsg{Code: 'Z', Text: "Z"})

	assert.Equal(t, "XtaZl", model.editInputs[titleFieldKey].input.Value())
}

func TestEscapeCancelsEditingAndRestoresTheRows(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, titleFieldKey, "discarded")

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEscape})

	assert.False(t, model.IsEditing())
	assert.Equal(t, displayMode, model.mode)
	assert.Zero(t, model.cursorPosition)
	assert.Equal(t, noEditFieldKey, model.focusedField)
	require.Len(t, model.trackRows, 5)
	assert.Equal(t, "Xtal", model.trackRows[0].value)
}

func TestCancelButtonCancelsEditing(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, titleFieldKey, "discarded")
	setFocus(model, noEditFieldKey, 1)

	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.False(t, model.IsEditing())
	assert.Equal(t, "Xtal", model.trackRows[0].value)
}

func TestSaveKeepsEditingUntilTheRootConfirms(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, titleFieldKey, "Edited")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{titleProperty: {"Edited"}},
	}, returnedAction)
	assert.True(t, model.IsEditing(), "the root owns leaving edit mode once the write lands")
}

func TestSaveWithoutChangesLeavesEditModeWithoutAnAction(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.NoAction{}, returnedAction)
	assert.False(t, model.IsEditing())
}

func TestSaveSplitsMultiValueFieldsOnTheSeparator(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, genreFieldKey, "ambient; techno ; ")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{genreProperty: {"ambient", "techno"}},
	}, returnedAction)
}

func TestSaveWritesSingleValueFieldsOnce(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.FileMetatags{"TITLE": {"First", "Second"}})
	startEditing(t, model)

	require.Equal(
		t,
		"First",
		model.editInputs[titleFieldKey].input.Value(),
		"single-value fields seed from the first value",
	)
	setInputValue(model, titleFieldKey, "Edited; Kept")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{titleProperty: {"Edited; Kept"}},
	}, returnedAction)
}

func TestSaveClearsEmptyFields(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, titleFieldKey, "")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{titleProperty: nil},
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
			wantChanges: map[string][]string{trackNumberProperty: {"3"}},
		},
		{
			name:        "total only",
			number:      "1",
			total:       "12",
			wantChanges: map[string][]string{trackTotalProperty: {"12"}},
		},
		{
			name:        "number and total",
			number:      "3",
			total:       "12",
			wantChanges: map[string][]string{trackNumberProperty: {"3"}, trackTotalProperty: {"12"}},
		},
		{
			name:        "empty number clears it",
			number:      "",
			total:       "13",
			wantChanges: map[string][]string{trackNumberProperty: nil},
		},
		{
			name:        "empty number and total clear both",
			number:      "",
			total:       "",
			wantChanges: map[string][]string{trackNumberProperty: nil, trackTotalProperty: nil},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := openTestModel(t)
			startEditing(t, model)
			setInputValue(model, trackNumberFieldKey, test.number)
			setInputValue(model, trackTotalFieldKey, test.total)
			setFocus(model, noEditFieldKey, 0)

			returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

			assert.Equal(t, action.FileMetatagsSaveAction{
				TrackPath: testTrackPath,
				Changes:   test.wantChanges,
			}, returnedAction)
		})
	}
}

func TestSaveWritesTheTrackTotalWhenTheNumberIsMissing(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.FileMetatags{trackTotalProperty: {"13"}})
	startEditing(t, model)
	setInputValue(model, trackTotalFieldKey, "14")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{trackTotalProperty: {"14"}},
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
				trackNumberProperty: {"2"},
				trackTotalProperty:  {"30"},
			},
		},
		{
			name:   "total only splits the embedded total",
			number: "1",
			total:  "12",
			wantChanges: map[string][]string{
				trackNumberProperty: {"1"},
				trackTotalProperty:  {"12"},
			},
		},
		{
			name:   "both split the embedded total",
			number: "2",
			total:  "12",
			wantChanges: map[string][]string{
				trackNumberProperty: {"2"},
				trackTotalProperty:  {"12"},
			},
		},
		{
			name:   "clearing the total splits the number",
			number: "1",
			total:  "",
			wantChanges: map[string][]string{
				trackNumberProperty: {"1"},
				trackTotalProperty:  nil,
			},
		},
		{
			name:   "clearing the number keeps the total",
			number: "",
			total:  "30",
			wantChanges: map[string][]string{
				trackNumberProperty: nil,
				trackTotalProperty:  {"30"},
			},
		},
		{
			name:   "clearing both removes them",
			number: "",
			total:  "",
			wantChanges: map[string][]string{
				trackNumberProperty: nil,
				trackTotalProperty:  nil,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := newTestModel(t)
			model.Open(testTrackPath, audio.FileMetatags{"TRACKNUMBER": {"1/30"}})
			startEditing(t, model)

			setInputValue(model, trackNumberFieldKey, test.number)
			setInputValue(model, trackTotalFieldKey, test.total)
			setFocus(model, noEditFieldKey, 0)

			returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

			assert.Equal(t, action.FileMetatagsSaveAction{
				TrackPath: testTrackPath,
				Changes:   test.wantChanges,
			}, returnedAction)
		})
	}
}

func TestSaveFixesAnEmbeddedTrackTotalWhenAnotherFieldChanges(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.FileMetatags{"TRACKNUMBER": {"1/30"}})
	startEditing(t, model)
	setInputValue(model, titleFieldKey, "Edited")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			titleProperty:       {"Edited"},
			trackNumberProperty: {"1"},
			trackTotalProperty:  {"30"},
		},
	}, returnedAction)
}

func TestSaveWithoutChangesLeavesAnEmbeddedTrackTotalAlone(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.FileMetatags{"TRACKNUMBER": {"1/30"}})
	startEditing(t, model)
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.NoAction{}, returnedAction)
	assert.False(t, model.IsEditing())
}

func TestTheTrackNumberInputTakesDigitsOnly(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, trackNumberFieldKey, 0)

	model.HandleMessage(tea.KeyPressMsg{Code: 'a', Text: "a"})
	model.HandleMessage(tea.KeyPressMsg{Code: '/', Text: "/"})
	assert.Equal(t, "1", model.editInputs[trackNumberFieldKey].input.Value())

	model.HandleMessage(tea.KeyPressMsg{Code: '2', Text: "2"})
	assert.Equal(t, "12", model.editInputs[trackNumberFieldKey].input.Value())
}

func TestTheDateInputInsertsSeparatorsWhileTyping(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, dateFieldKey, 0)
	setInputValue(model, dateFieldKey, "")

	typeDigits(model, "1992")
	assert.Equal(t, "1992", model.editInputs[dateFieldKey].input.Value())

	model.HandleMessage(tea.KeyPressMsg{Code: '-', Text: "-"})
	assert.Equal(t, "1992", model.editInputs[dateFieldKey].input.Value(), "the separators are inserted automatically")

	typeDigits(model, "02")
	assert.Equal(t, "1992-02", model.editInputs[dateFieldKey].input.Value())

	typeDigits(model, "12")
	assert.Equal(t, "1992-02-12", model.editInputs[dateFieldKey].input.Value())
}

func TestTheInputKeepsTheWholeValueVisibleAfterGrowth(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, titleFieldKey, 0)

	model.HandleMessage(tea.KeyPressMsg{Code: 'Z', Text: "Z"})

	assert.Contains(
		t,
		testutil.StripANSI(model.editInputs[titleFieldKey].input.View()),
		model.editInputs[titleFieldKey].input.Value(),
	)
}

func TestTheDateInputKeepsTheWholeValueVisibleWhenASeparatorAppears(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, dateFieldKey, 0)
	setInputValue(model, dateFieldKey, "")
	model.syncInputWidth()

	typeDigits(model, "19920")

	assert.Equal(t, "1992-0", model.editInputs[dateFieldKey].input.Value())
	assert.Contains(t, testutil.StripANSI(model.editInputs[dateFieldKey].input.View()), "1992-0")
}

func TestEditModeKeepsANonCanonicalSeedUntilTheFieldIsEdited(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.FileMetatags{
		"TITLE": {"Timed date"},
		"DATE":  {"1992-02-12T00:00:00"},
	})
	startEditing(t, model)

	assert.Equal(
		t,
		"1992-02-12T00:00:00",
		model.editInputs[dateFieldKey].input.Value(),
		"opening edit mode must not rewrite the seed",
	)

	setFocus(model, dateFieldKey, 0)
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyLeft})
	model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyRight})
	assert.Equal(
		t,
		"1992-02-12T00:00:00",
		model.editInputs[dateFieldKey].input.Value(),
		"moving the cursor must not rewrite the seed",
	)

	setInputValue(model, titleFieldKey, "Edited")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{titleProperty: {"Edited"}},
	}, returnedAction)
}

func TestPastingIntoAMaskedInputDropsTheInvalidCharacters(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, trackNumberFieldKey, 0)
	setInputValue(model, trackNumberFieldKey, "")

	model.HandleMessage(tea.PasteMsg{Content: "12a3"})

	assert.Equal(t, "123", model.editInputs[trackNumberFieldKey].input.Value())
}

func TestSaveRejectsAnInvalidDateAndKeepsEditing(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, dateFieldKey, "1992-13-01")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assertValidationFailedAction(t, returnedAction, []string{dateValidationText})
	assert.True(t, model.IsEditing(), "a rejected save must keep the draft")
	assert.Equal(t, "1992-13-01", model.editInputs[dateFieldKey].input.Value())
	assert.Equal(t, dateFieldKey, model.focusedField, "the first invalid field takes the focus")
}

func TestSaveRejectsATrackNumberWithNonDigits(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, trackNumberFieldKey, "1a")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assertValidationFailedAction(t, returnedAction, []string{"the track number only takes digits x_x"})
	assert.True(t, model.IsEditing())
}

func TestSaveUpgradesAYearToADate(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audioFileMetatagsWithYearOnly())
	startEditing(t, model)
	setInputValue(model, dateFieldKey, "1992-02-12")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			dateProperty: {"1992-02-12"},
			yearProperty: nil,
		},
	}, returnedAction)
}

func TestSaveDowngradesADateToAYear(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, dateFieldKey, "1992")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			yearProperty: {"1992"},
			dateProperty: nil,
		},
	}, returnedAction)
}

func TestSaveClearsTheDateAndTheYear(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.FileMetatags{
		"TITLE": {"Both dates"},
		"DATE":  {"1992-02-12"},
		"YEAR":  {"1992"},
	})
	startEditing(t, model)
	setInputValue(model, dateFieldKey, "")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes: map[string][]string{
			dateProperty: nil,
			yearProperty: nil,
		},
	}, returnedAction)
}

func TestSaveReportsEveryInvalidField(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, trackNumberFieldKey, "1a")
	setInputValue(model, dateFieldKey, "1992-13")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assertValidationFailedAction(
		t,
		returnedAction,
		[]string{"the track number only takes digits x_x", dateValidationText},
	)
}

func TestSaveDoesNotBlockOnInvalidValuesTheUserDidNotChange(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audio.FileMetatags{
		"TITLE": {"Broken date"},
		"DATE":  {"not-a-date"},
	})
	startEditing(t, model)
	setInputValue(model, titleFieldKey, "Edited")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{titleProperty: {"Edited"}},
	}, returnedAction)
}

func TestSaveWritesADateWithDashes(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setInputValue(model, dateFieldKey, "19920305")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.FileMetatagsSaveAction{
		TrackPath: testTrackPath,
		Changes:   map[string][]string{dateProperty: {"1992-03-05"}},
	}, returnedAction)
}

func TestSaveIgnoresADateRetypedWithTheSameDigits(t *testing.T) {
	t.Parallel()

	model := openTestModel(t)
	startEditing(t, model)
	setFocus(model, dateFieldKey, 0)
	setInputValue(model, dateFieldKey, "")
	typeDigits(model, "19920212")
	setFocus(model, noEditFieldKey, 0)

	returnedAction := model.HandleMessage(tea.KeyPressMsg{Code: tea.KeyEnter})

	assert.Equal(t, action.NoAction{}, returnedAction)
	assert.False(t, model.IsEditing())
}

func TestDateSeedsFromTheYearProperty(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.Open(testTrackPath, audioFileMetatagsWithYearOnly())

	startEditing(t, model)

	require.Len(t, model.editInputs, 10)
	require.Len(t, model.editOrder, 10)
	assert.Equal(t, dateProperty, model.editInputs[dateFieldKey].field.property)
	assert.Equal(t, "1992", model.editInputs[dateFieldKey].field.value)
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
