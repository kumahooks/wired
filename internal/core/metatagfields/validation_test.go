package metatagfields

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDateValidationMessage(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"1992", "1992-02", "1992-02-12"} {
		assert.Empty(t, dateValidationMessage(value), value)
	}

	for _, value := range []string{"1992-13", "1992-02-30", "1992-2-1", "1992-02/12", "1992/02/12", "12-02-1992", "1992-", "19920212"} {
		assert.Equal(t, DateValidationText, dateValidationMessage(value), value)
	}
}

func TestIsDigits(t *testing.T) {
	t.Parallel()

	assert.True(t, isDigits("1992"))
	assert.False(t, isDigits(""))
	assert.False(t, isDigits("19 92"))
	assert.False(t, isDigits("19a2"))
}
