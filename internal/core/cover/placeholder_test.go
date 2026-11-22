package cover

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaceholderDecodes(t *testing.T) {
	t.Parallel()

	placeholder := Placeholder()

	require.NotNil(t, placeholder)
	assert.Positive(t, placeholder.Bounds().Dx())
	assert.Positive(t, placeholder.Bounds().Dy())
}
