package metatagfields

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaskTakesTheFieldCharacterSet(t *testing.T) {
	t.Parallel()

	assert.True(t, DigitsMask.AcceptsText("1234"))
	assert.False(t, DigitsMask.AcceptsText("12/3"))
	assert.Equal(t, "123", DigitsMask.Apply("1a2/3"))

	assert.True(t, DateMask.AcceptsText("19920212"))
	assert.False(t, DateMask.AcceptsText("1992-02"))
	assert.Equal(t, "19920212", DateMask.Apply("1992-02/12"))

	assert.True(t, FreeTextMask.AcceptsText("Xtal!"))
	assert.Equal(t, MaxTrackNumberDigits, DigitsMask.CharLimit())
	assert.Equal(t, MaxTagFieldRunes, FreeTextMask.CharLimit())
}

func TestFormatDateInsertsTheSeparators(t *testing.T) {
	t.Parallel()

	tests := []struct {
		value string
		want  string
	}{
		{value: "", want: ""},
		{value: "1992", want: "1992"},
		{value: "19920", want: "1992-0"},
		{value: "199202", want: "1992-02"},
		{value: "1992021", want: "1992-02-1"},
		{value: "19920212", want: "1992-02-12"},
		{value: "1992-02-12", want: "1992-02-12"},
		{value: "199202123456", want: "1992-02-12"},
		{value: "19a9x20b212", want: "1992-02-12"},
	}

	for _, test := range tests {
		assert.Equal(t, test.want, formatDate(test.value), test.value)
	}
}

func TestCursorPositionFollowsTheDigits(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 4, DigitsBeforePosition("1992-02", 5))
	assert.Equal(t, 7, PositionAfterDigits("1992-02-12", 6))
	assert.Zero(t, PositionAfterDigits("1992-02-12", 0))
	assert.Equal(t, 10, PositionAfterDigits("1992-02-12", 8))
}
