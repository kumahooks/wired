package metatags

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
)

func TestEditMaskTakesTheFieldsCharacterSet(t *testing.T) {
	t.Parallel()

	assert.True(t, digitsMask.acceptsText("1234"))
	assert.False(t, digitsMask.acceptsText("12/3"))
	assert.Equal(t, "123", digitsMask.apply("1a2/3"))

	assert.True(t, dateMask.acceptsText("19920212"))
	assert.False(t, dateMask.acceptsText("1992-02"))
	assert.Equal(t, "19920212", dateMask.apply("1992-02/12"))

	assert.True(t, freeTextMask.acceptsText("Xtal!"))
	assert.Equal(t, maxTrackNumberDigits, digitsMask.charLimit())
	assert.Equal(t, maxTagFieldRunes, freeTextMask.charLimit())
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

	assert.Equal(t, 4, digitsBeforePosition("1992-02", 5))
	assert.Equal(t, 7, positionAfterDigits("1992-02-12", 6))
	assert.Zero(t, positionAfterDigits("1992-02-12", 0))
	assert.Equal(t, 10, positionAfterDigits("1992-02-12", 8))
}

func TestEditMaskFiltersTypedAndPastedText(t *testing.T) {
	t.Parallel()

	assert.Nil(t, digitsMask.filterMessage(tea.KeyPressMsg{Code: 'a', Text: "a"}))
	assert.Equal(t,
		tea.KeyPressMsg{Code: '1', Text: "1"},
		digitsMask.filterMessage(tea.KeyPressMsg{Code: '1', Text: "1"}),
	)
	assert.Equal(t,
		tea.KeyPressMsg{Code: tea.KeyBackspace},
		digitsMask.filterMessage(tea.KeyPressMsg{Code: tea.KeyBackspace}),
	)
	assert.Equal(t,
		tea.PasteMsg{Content: "123"},
		digitsMask.filterMessage(tea.PasteMsg{Content: "1a2/3"}),
	)
	assert.Nil(t, digitsMask.filterMessage(tea.PasteMsg{Content: "a"}))
	assert.Equal(t,
		tea.PasteMsg{Content: "19920212"},
		dateMask.filterMessage(tea.PasteMsg{Content: "1992-02-12"}),
	)
}
