package lastfm

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"wired/internal/core/scrobble"
	"wired/internal/core/testutil"
)

func TestRenderUnauthenticated(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	testutil.AssertSnapshot(t, "render_unauthenticated", model.Render(80, 40))
}

func TestRenderAuthenticated(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatedClient("kuma"))

	testutil.AssertSnapshot(t, "render_authenticated", model.Render(80, 40))
}

func TestRenderAuthenticating(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatingClient())

	testutil.AssertSnapshot(t, "render_authenticating", model.Render(80, 40))
}

func TestRenderTinyWindowShowsSizeMessage(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	rendered := testutil.StripANSI(model.Render(36, 6))
	assert.Contains(t, rendered, "the window is too small", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "last.fm view.", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, usernameLabel, "render output:\n%s", rendered)

	testutil.AssertSnapshot(t, "render_tiny_window", model.Render(36, 6))
}

func TestRenderCommonWindowDoesNotShowSizeMessage(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	rendered := testutil.StripANSI(model.Render(80, 24))
	assert.NotContains(t, rendered, "the window is too small", "render output:\n%s", rendered)
	assert.Contains(t, rendered, usernameLabel, "render output:\n%s", rendered)
}

func TestRenderBoundaryWidthSwitchesTier(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())
	minimumWidth, _ := minimumWindowSize(model)

	// at exactly the grid width the account card fits, one column narrower it drops.
	withCard := testutil.StripANSI(model.Render(minimumWidth, 40))
	assert.Contains(t, withCard, usernameLabel, "render output:\n%s", withCard)

	withoutCard := testutil.StripANSI(model.Render(minimumWidth-1, 40))
	assert.Contains(t, withoutCard, "the window is too small", "render output:\n%s", withoutCard)
}

func TestRenderBoundaryHeightSwitchesTier(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())
	_, minimumHeight := minimumWindowSize(model)
	fullHeight := minimumHeight + authStatusHeight

	// at the height that fits the status block it renders, one row shorter it drops (grid still fits).
	authenticatingModel := New(testutil.DefaultKeyMap(t), newAuthenticatingClient())

	withStatus := testutil.StripANSI(authenticatingModel.Render(80, fullHeight))
	assert.Contains(t, withStatus, authenticatingStatusText, "render output:\n%s", withStatus)

	statusDropped := testutil.StripANSI(authenticatingModel.Render(80, fullHeight-1))
	assert.Contains(t, statusDropped, usernameLabel, "render output:\n%s", statusDropped)
	assert.NotContains(t, statusDropped, authenticatingStatusText, "render output:\n%s", statusDropped)

	// at the minimum height the grid fits, one row shorter it degrades to the message.
	degenerate := testutil.StripANSI(model.Render(80, minimumHeight-1))
	assert.Contains(t, degenerate, "the window is too small", "render output:\n%s", degenerate)
}

func TestRenderShowsUsernameWhenAuthenticated(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatedClient("kuma"))

	rendered := testutil.StripANSI(model.Render(80, 40))
	assert.Contains(t, rendered, "kuma", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, usernameEmptyValue, "render output:\n%s", rendered)
}

func TestRenderShowsEmptyPlaceholderWhenNotAuthenticated(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	rendered := testutil.StripANSI(model.Render(80, 40))
	assert.Contains(t, rendered, usernameEmptyValue, "render output:\n%s", rendered)
}

func TestRenderShowsAuthenticatingStatus(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatingClient())

	rendered := testutil.StripANSI(model.Render(80, 40))
	assert.Contains(t, rendered, authenticatingStatusText, "render output:\n%s", rendered)
}

func TestRenderHidesAuthenticatingStatusWhenIdle(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	rendered := testutil.StripANSI(model.Render(80, 40))
	assert.NotContains(t, rendered, authenticatingStatusText, "render output:\n%s", rendered)
}

func TestRenderShowsButtonsPerAuthState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		client         *scrobble.Client
		wantVisible    []string
		wantNotVisible []string
	}{
		{
			name:        "unauthenticated shows only the get-token button",
			client:      scrobble.New(),
			wantVisible: []string{authGetTokenLabel},
			wantNotVisible: []string{
				authCancelGetTokenLabel,
				authEraseSessionLabel,
			},
		},
		{
			name:        "authenticating shows only the abort button",
			client:      newAuthenticatingClient(),
			wantVisible: []string{authCancelGetTokenLabel},
			wantNotVisible: []string{
				authGetTokenLabel,
				authEraseSessionLabel,
			},
		},
		{
			name:        "authenticated shows the get-token and clear-session buttons",
			client:      newAuthenticatedClient("kuma"),
			wantVisible: []string{authGetTokenLabel, authEraseSessionLabel},
			wantNotVisible: []string{
				authCancelGetTokenLabel,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			model := New(testutil.DefaultKeyMap(t), test.client)

			rendered := testutil.StripANSI(model.Render(80, 40))
			for _, label := range test.wantVisible {
				assert.Contains(t, rendered, label, "render output:\n%s", rendered)
			}
			for _, label := range test.wantNotVisible {
				assert.NotContains(t, rendered, label, "render output:\n%s", rendered)
			}
		})
	}
}

func TestRenderFitsWindow(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), newAuthenticatedClient("kuma"))
	minimumWidth, minimumHeight := minimumWindowSize(model)

	for _, windowSize := range []struct {
		width  int
		height int
	}{
		{80, 40}, // default grid window.
		{minimumWidth, minimumHeight + authStatusHeight}, // exact grid fit with the status block.
		{minimumWidth - 1, minimumHeight},                // width fallback.
		{80, minimumHeight - 1},                          // height fallback.
		{120, 40},                                        // wide window.
		{36, 6},                                          // tiny window.
	} {
		rendered := model.Render(windowSize.width, windowSize.height)
		assert.True(
			t,
			lipgloss.Height(rendered) <= windowSize.height && lipgloss.Width(rendered) <= windowSize.width,
			"render at %dx%d overflows the window:\n%s",
			windowSize.width,
			windowSize.height,
			testutil.StripANSI(rendered),
		)

		lines := strings.Split(testutil.StripANSI(rendered), "\n")
		lastLine := lines[len(lines)-1]
		assert.True(
			t,
			strings.HasPrefix(lastLine, "╰") && strings.HasSuffix(lastLine, "╯"),
			"render at %dx%d clipped the card's bottom border:\n%s",
			windowSize.width,
			windowSize.height,
			testutil.StripANSI(rendered),
		)
	}
}

// minimumWindowSize returns the smallest window that fits the header and the account grid.
func minimumWindowSize(model *Model) (width int, height int) {
	gridWidth, gridHeight := lipgloss.Size(model.renderGrid())
	return gridWidth + frameOverhead, lipgloss.Height(model.renderHeader()) + gridHeight + frameVerticalOverhead
}
