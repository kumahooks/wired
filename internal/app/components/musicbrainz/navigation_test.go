package musicbrainz

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/core/metatagfields"
)

func TestVisibleButtonsOnlyInReviewMode(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	assert.Empty(t, model.visibleButtons())

	model.Open(testTrackPath, sampleMetatags(), nil)
	assert.Empty(t, model.visibleButtons())

	model.OpenReview(sampleMetadata())
	require.Equal(t, []button{
		{label: applyButtonLabel, action: applyAction},
		{label: cancelButtonLabel, action: cancelAction},
	}, model.visibleButtons())
}

func TestClampedCursorPosition(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	model.cursorPosition = -1
	assert.Zero(t, model.clampedCursorPosition())
	model.cursorPosition = 5
	assert.Equal(t, 1, model.clampedCursorPosition())
	assert.Equal(t, cancelAction, model.currentButton().action)
}

func TestMoveButtonFocusWraps(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	model.cursorPosition = 0

	model.moveButtonFocus(-1)
	assert.Equal(t, cancelAction, model.currentButton().action)
	model.moveButtonFocus(1)
	assert.Equal(t, applyAction, model.currentButton().action)
}

func TestMoveButtonFocusWithoutButtonsIsNoOp(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.cursorPosition = 1

	model.moveButtonFocus(1)

	assert.Equal(t, 1, model.cursorPosition)
}

func TestFocusedButtonPositionHidesWhenFieldFocused(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	model.focusedField = metatagfields.TitleFieldKey

	assert.Equal(t, -1, model.focusedButtonPosition())

	model.focusedField = metatagfields.NoFieldKey
	assert.Equal(t, 0, model.focusedButtonPosition())
}

func TestMoveReviewFocusWrapsFieldsToButtonsAndBack(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	fieldCount := len(model.diffs)
	require.Positive(t, fieldCount)

	// Buttons point down into the first field and up into the last field.
	model.moveReviewFocus(1)
	assert.Equal(t, model.diffs[0].field.Key, model.focusedField)
	model.focusedField = metatagfields.NoFieldKey
	model.moveReviewFocus(-1)
	assert.Equal(t, model.diffs[fieldCount-1].field.Key, model.focusedField)

	// The last field points down to the first button.
	model.moveReviewFocus(1)
	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
	assert.Zero(t, model.cursorPosition)

	// The first button points up to the last field.
	model.moveReviewFocus(-1)
	assert.Equal(t, model.diffs[fieldCount-1].field.Key, model.focusedField)
}

func TestMoveReviewFocusMovesBetweenFields(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	model.moveReviewFocus(1)

	model.moveReviewFocus(1)

	assert.Equal(t, model.diffs[1].field.Key, model.focusedField)
}

func TestMoveReviewFocusWithoutDiffsIsNoOp(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.cursorPosition = 1

	model.moveReviewFocus(1)

	assert.Equal(t, metatagfields.NoFieldKey, model.focusedField)
	assert.Equal(t, 1, model.cursorPosition)
}

func TestReviewFieldPosition(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())

	assert.Equal(t, 0, model.reviewFieldPosition(model.diffs[0].field.Key))
	assert.Equal(t, len(model.diffs)-1, model.reviewFieldPosition(model.diffs[len(model.diffs)-1].field.Key))
	assert.Equal(t, -1, model.reviewFieldPosition(metatagfields.NoFieldKey))
}

func TestToggleDiff(t *testing.T) {
	t.Parallel()

	model := openReviewModel(t, sampleMetadata())
	fieldKey := model.diffs[0].field.Key
	require.True(t, model.diffs[0].accepted)

	model.toggleDiff(fieldKey)
	assert.False(t, model.diffs[0].accepted)
	model.toggleDiff(fieldKey)
	assert.True(t, model.diffs[0].accepted)

	model.toggleDiff("missing")
	assert.True(t, model.diffs[0].accepted)
}
