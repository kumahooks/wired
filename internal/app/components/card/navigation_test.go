package card

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnsureFocusedRowVisibleNoShiftInsideWindow(t *testing.T) {
	t.Parallel()

	// a cursor walking inside the visible window leaves the offset untouched.
	assert.Equal(t, 0, ensureFocusedRowVisible(0, 0, 5, 4))
	assert.Equal(t, 0, ensureFocusedRowVisible(0, 2, 5, 4))
	assert.Equal(t, 0, ensureFocusedRowVisible(0, 3, 5, 4))
}

func TestEnsureFocusedRowVisibleShiftsAtEdges(t *testing.T) {
	t.Parallel()

	// stepping past the window's bottom shifts the offset the minimum needed.
	assert.Equal(t, 1, ensureFocusedRowVisible(0, 4, 5, 4))
	// from offset 1, focusing the last row requests offset 2, but the valid range clamps it to 1.
	assert.Equal(t, 1, ensureFocusedRowVisible(1, 5, 5, 4))

	// stepping above the window's top snaps the offset to the cursor.
	assert.Equal(t, 0, ensureFocusedRowVisible(3, 0, 5, 4))
}

func TestEnsureFocusedRowVisibleClampsToMaxOffset(t *testing.T) {
	t.Parallel()

	// with 5 rows and an inner height of 4, offset 1 is the deepest possible window.
	assert.Equal(t, 1, ensureFocusedRowVisible(2, 4, 5, 4))

	// rows fitting the window leave no room to scroll in either direction.
	assert.Equal(t, 0, ensureFocusedRowVisible(1, 2, 4, 4))
}

func TestEnsureFocusedRowVisibleStaleOffsetDrift(t *testing.T) {
	t.Parallel()

	// an offset left over from a taller row set clamps back into the valid range.
	assert.Equal(t, 0, ensureFocusedRowVisible(2, 0, 5, 4))
	assert.Equal(t, 0, ensureFocusedRowVisible(-5, 1, 5, 4))

	// a row count of zero has no valid window.
	assert.Equal(t, 0, ensureFocusedRowVisible(3, 0, 0, 4))
}

func TestEnsureFocusedRowVisibleInnerHeightBelowOne(t *testing.T) {
	t.Parallel()

	// an inner height below one row has no valid window: every cursor satisfies the top-edge check (the window is empty),
	// so the offset shifts and only a floor of 0 remains when the cursor sits at offset 0's exit.
	assert.Equal(t, 1, ensureFocusedRowVisible(0, 0, 5, 0))
	assert.Equal(t, 1, ensureFocusedRowVisible(2, 1, 5, 0))
	assert.Equal(t, 4, ensureFocusedRowVisible(0, 2, 5, -1))
}
