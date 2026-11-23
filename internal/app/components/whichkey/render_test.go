package whichkey

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"wired/internal/app/action"
	"wired/internal/core/testutil"
)

func TestRenderRectangleAtExpectedCardHeight(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	rendered := model.Render(40, 10)
	lines := strings.Split(testutil.StripANSI(rendered), "\n")

	// The default test bindings fit a single row at 40 columns minus the icon's width.
	assert.Len(t, lines, model.cardHeight(2), "card must render padding, action rows, gap, and hint")
	for index, line := range lines {
		assert.Equal(t, 40, lipgloss.Width(line), "card line %d must span the full window width", index)
	}
}

func TestRenderContainsCommandEntry(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	rendered := testutil.StripANSI(model.Render(40, 10))

	assert.Contains(t, rendered, "ctrl+d -> quit")
	assert.Contains(t, rendered, "R -> 󰑓 reload config")
}

func TestMappedActions(t *testing.T) {
	t.Parallel()

	bindings := testBindings(t)
	model := newTestModel(t)

	actions := model.mappedActions()

	require.Len(t, actions, len(bindings))

	for index, binding := range bindings {
		help := binding.Keys.Help()
		glyph, _ := actionGlyph(binding.Action, model.nerdFont)
		assert.Equal(
			t,
			model.renderEntry(help.Key, help.Desc, glyph),
			actions[index].text,
		)
		assert.Equal(t, lipgloss.Width(actions[index].text), actions[index].width)
	}
}

func TestRenderSnapshot(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	testutil.AssertSnapshot(t, "render_default", model.Render(40, 10))
}

func TestRenderASCIISnapshot(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	model.SetNerdFont(false)

	testutil.AssertSnapshot(t, "render_default_ascii", model.Render(40, 10))
}

func TestSortActionsRanksLowerUpperDigitCombo(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	actions := []actionEntry{
		model.actionEntry("ctrl+d", "quit", ""),
		model.actionEntry("5", "digit", ""),
		model.actionEntry("Q", "uppercase", ""),
		model.actionEntry("a", "lowercase", ""),
		model.actionEntry("tab", "combo", ""),
		model.actionEntry("B", "uppercase", ""),
	}

	sortActions(actions)
	keys := make([]string, len(actions))
	for index, entry := range actions {
		keys[index] = entry.key
	}

	assert.Equal(t, []string{"a", "B", "Q", "5", "ctrl+d", "tab"}, keys)
}

func TestLayoutRowsFixedColumnWidth(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	actions := []actionEntry{
		model.actionEntry("a", "one", ""),
		model.actionEntry("b", "two", ""),
		model.actionEntry("c", "three", ""),
		model.actionEntry("d", "four", ""),
		model.actionEntry("e", "five", ""),
		model.actionEntry("f", "six", ""),
	}

	rows := model.layoutRows(actions, 28, 24)

	require.Len(t, rows, 3)
	assert.Equal(
		t,
		10+columnGap+9,
		lipgloss.Width(testutil.StripANSI(rows[0])),
		"row 0 spans its two columns' own widths",
	)
	assert.Equal(
		t,
		10+columnGap+8,
		lipgloss.Width(testutil.StripANSI(rows[2])),
		"row 2 is trimmed on the last column's padding",
	)

	assert.Equal(t, "a -> one    d -> four", testutil.StripANSI(rows[0]))
	assert.Equal(t, "c -> three  f -> six", testutil.StripANSI(rows[2]))
}

func TestLayoutRowsSingleColumnOnNarrowWindow(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	actions := []actionEntry{
		model.actionEntry("ctrl+d", "quit", ""),
	}

	rows := model.layoutRows(actions, 10, 24)

	assert.Len(t, rows, 1)
	assert.Equal(t, "ctrl+d -> quit", testutil.StripANSI(rows[0]))
}

func TestLayoutRowsGrowsColumnsWhenRowsCannotFitEveryEntry(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	actionList := []struct {
		key         string
		description string
	}{
		{"a", "one"},
		{"b", "two"},
		{"c", "three"},
		{"d", "four"},
		{"e", "five"},
		{"f", "six"},
		{"g", "seven"},
		{"h", "eight"},
		{"i", "nine"},
		{"j", "ten"},
	}
	actions := make([]actionEntry, 0, len(actionList))
	for _, entry := range actionList {
		actions = append(actions, model.actionEntry(entry.key, entry.description, ""))
	}

	// A window whose height bound (1 row at windowHeight 8) is smaller than the width-driven row count, so the layout
	// must grow columns to hold every entry.
	rows := model.layoutRows(actions, 30, 8)

	require.Len(t, rows, 1)
	flattened := testutil.StripANSI(rows[0])
	for _, description := range []string{"one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"} {
		assert.Contains(t, flattened, description)
	}
}

func TestLayoutRowsGrowsColumnsWhenHeightBoundTruncatesRows(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)
	actionList := []struct {
		key         string
		description string
	}{
		{"a", "one"},
		{"b", "two"},
		{"c", "three"},
		{"d", "four"},
		{"e", "five"},
		{"f", "six"},
	}
	actions := make([]actionEntry, 0, len(actionList))
	for _, entry := range actionList {
		actions = append(actions, model.actionEntry(entry.key, entry.description, ""))
	}

	// The width allows two columns (3 rows each) but the height allows only 2 rows, so columns grow to 3.
	rows := model.layoutRows(actions, 30, 10)

	require.Len(t, rows, 2)
	flattened := testutil.StripANSI(strings.Join(rows, " "))
	for _, description := range []string{"one", "two", "three", "four", "five", "six"} {
		assert.Contains(t, flattened, description)
	}
}

func TestRenderEntry(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	assert.Contains(t, testutil.StripANSI(model.renderEntry("R", "reload config", "󰑓")), "reload config")
	assert.Equal(
		t,
		"ctrl+d -> quit",
		testutil.StripANSI(model.renderEntry("ctrl+d", "quit", "")),
		"a missing glyph leaves the description alone",
	)
}

func TestRenderNarrowWindowSnapshot(t *testing.T) {
	t.Parallel()

	model := newTestModel(t)

	testutil.AssertSnapshot(t, "render_narrow_window", model.Render(16, 20))
}

func TestActionGlyph(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		element   action.Action
		nerdFont  bool
		wantGlyph string
		wantOK    bool
	}{
		{"reload config nerd glyph", action.ReloadConfigAction{}, true, "󰑓", true},
		{"reload config portable glyph", action.ReloadConfigAction{}, false, "R", true},
		{"library stats nerd glyph", action.OpenLibraryStatsAction{}, true, "󱖫", true},
		{"library stats portable glyph", action.OpenLibraryStatsAction{}, false, "S", true},
		{"lastfm nerd glyph", action.OpenLastfmAction{}, true, "󰒿", true},
		{"lastfm portable glyph", action.OpenLastfmAction{}, false, "L", true},
		{"file metatags nerd glyph", action.OpenFileMetatagsAction{}, true, "", true},
		{"file metatags portable glyph", action.OpenFileMetatagsAction{}, false, "V", true},
		{"enqueue nerd glyph", action.EnqueueAction{ClearBefore: false}, true, "󰷞", true},
		{"enqueue portable glyph", action.EnqueueAction{ClearBefore: false}, false, "+", true},
		{"enqueue and clear nerd glyph", action.EnqueueAction{ClearBefore: true}, true, "󰝛", true},
		{"enqueue and clear portable glyph", action.EnqueueAction{ClearBefore: true}, false, "++", true},
		{"pop track nerd glyph", action.PopTrackAction{}, true, "", true},
		{"pop track portable glyph", action.PopTrackAction{}, false, "x", true},
		{"repeat mode nerd glyph", action.ToggleRepeatModeAction{}, true, "󰑖", true},
		{"repeat mode portable glyph", action.ToggleRepeatModeAction{}, false, "r", true},
		{"play mode nerd glyph", action.TogglePlayModeAction{}, true, "", true},
		{"play mode portable glyph", action.TogglePlayModeAction{}, false, "m", true},
		{"clear playlist nerd glyph", action.ClearPlaylistAction{}, true, "\uea81", true},
		{"clear playlist portable glyph", action.ClearPlaylistAction{}, false, "X", true},
		{"toggle mute nerd glyph", action.ToggleVolumeMuteAction{}, true, "", true},
		{"toggle mute portable glyph", action.ToggleVolumeMuteAction{}, false, "v", true},
		{"non-action has no glyph", action.QuitAction{}, true, "", false},
		{"non-action has no portable glyph", action.QuitAction{}, false, "", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			glyph, ok := actionGlyph(test.element, test.nerdFont)
			assert.Equal(t, test.wantGlyph, glyph)
			assert.Equal(t, test.wantOK, ok)
		})
	}
}
