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

	rendered := testutil.StripANSI(model.Render(40, 10))
	assert.Contains(t, rendered, "the window is too small", "render output:\n%s", rendered)
	assert.Contains(t, rendered, "last.fm view.", "render output:\n%s", rendered)
	assert.NotContains(t, rendered, usernameLabel, "render output:\n%s", rendered)

	testutil.AssertSnapshot(t, "render_tiny_window", model.Render(40, 10))
}

func TestRenderBoundaryWidthSwitchesTier(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	// at exactly compactGridWidth the account card fits, one column narrower it drops.
	withCard := testutil.StripANSI(model.Render(compactGridWidth, 40))
	assert.Contains(t, withCard, usernameLabel, "render output:\n%s", withCard)

	withoutCard := testutil.StripANSI(model.Render(compactGridWidth-1, 40))
	assert.Contains(t, withoutCard, "the window is too small", "render output:\n%s", withoutCard)
}

func TestRenderBoundaryHeightSwitchesTier(t *testing.T) {
	t.Parallel()

	model := New(testutil.DefaultKeyMap(t), scrobble.New())

	// at exactly compactGridHeight the full card fits, one row shorter the auth status block drops (grid still fits).
	withGrid := testutil.StripANSI(model.Render(80, compactGridHeight))
	assert.Contains(t, withGrid, usernameLabel, "render output:\n%s", withGrid)

	statusDropped := testutil.StripANSI(model.Render(80, compactGridHeight-1))
	assert.Contains(t, statusDropped, usernameLabel, "render output:\n%s", statusDropped)

	// at minimumGridHeight the grid fits, one row shorter it degrades to the message.
	degenerate := testutil.StripANSI(model.Render(80, minimumGridHeight-1))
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

	for _, windowSize := range []struct {
		width  int
		height int
	}{
		{80, 40},                                  // default grid window.
		{compactGridWidth, compactGridHeight},     // exact compact-grid fit.
		{compactGridWidth - 1, compactGridHeight}, // width fallback.
		{80, compactGridHeight - 1},               // height fallback.
		{120, 40},                                 // wide window.
		{40, 10},                                  // tiny window.
	} {
		model := New(testutil.DefaultKeyMap(t), newAuthenticatedClient("kuma"))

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
