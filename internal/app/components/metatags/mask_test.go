package metatags

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/metatagfields"
)

func TestFilterMaskMessageFiltersTypedAndPastedText(t *testing.T) {
	t.Parallel()

	assert.Nil(t, filterMaskMessage(metatagfields.DigitsMask, tea.KeyPressMsg{Code: 'a', Text: "a"}))
	assert.Equal(t,
		tea.KeyPressMsg{Code: '1', Text: "1"},
		filterMaskMessage(metatagfields.DigitsMask, tea.KeyPressMsg{Code: '1', Text: "1"}),
	)
	assert.Equal(t,
		tea.KeyPressMsg{Code: tea.KeyBackspace},
		filterMaskMessage(metatagfields.DigitsMask, tea.KeyPressMsg{Code: tea.KeyBackspace}),
	)
	assert.Equal(t,
		tea.PasteMsg{Content: "123"},
		filterMaskMessage(metatagfields.DigitsMask, tea.PasteMsg{Content: "1a2/3"}),
	)
	assert.Nil(t, filterMaskMessage(metatagfields.DigitsMask, tea.PasteMsg{Content: "a"}))
	assert.Equal(t,
		tea.PasteMsg{Content: "19920212"},
		filterMaskMessage(metatagfields.DateMask, tea.PasteMsg{Content: "1992-02-12"}),
	)
}
