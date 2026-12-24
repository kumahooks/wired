package config

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// configsEqual compares two Configs treating nil and empty []string slices as equal.
func configsEqual(want Config, got Config) bool {
	cloneConfig := func(config Config) Config {
		output := config

		normalizeEmptyToNil := func(values []string) []string {
			if len(values) == 0 {
				return nil
			}

			return values
		}

		output.LibrariesPaths = normalizeEmptyToNil(output.LibrariesPaths)
		output.Keybinds.MoveLeft = normalizeEmptyToNil(output.Keybinds.MoveLeft)
		output.Keybinds.MoveRight = normalizeEmptyToNil(output.Keybinds.MoveRight)
		output.Keybinds.Select = normalizeEmptyToNil(output.Keybinds.Select)
		output.Keybinds.Quit = normalizeEmptyToNil(output.Keybinds.Quit)
		output.Keybinds.GoBack = normalizeEmptyToNil(output.Keybinds.GoBack)
		output.Keybinds.OpenActions = normalizeEmptyToNil(output.Keybinds.OpenActions)
		output.Keybinds.ChangeMode = normalizeEmptyToNil(output.Keybinds.ChangeMode)
		output.Keybinds.NextField = normalizeEmptyToNil(output.Keybinds.NextField)
		output.Keybinds.PreviousField = normalizeEmptyToNil(output.Keybinds.PreviousField)
		output.Keybinds.PlayPause = normalizeEmptyToNil(output.Keybinds.PlayPause)

		return output
	}

	return reflect.DeepEqual(cloneConfig(want), cloneConfig(got))
}

func TestDefaults(t *testing.T) {
	t.Parallel()

	defaults := Defaults()

	assert.Equal(t, "wire_d", defaults.Title)
	assert.True(t, defaults.ShowOnboarding)
	assert.True(t, defaults.NerdFont)
	assert.Empty(t, defaults.LibrariesPaths)
	assert.False(t, defaults.UnsafeSecretVaultFallback)
	assert.Equal(t, 5, defaults.Metatag.MusicBrainzMaxAttempts)
	assert.True(t, defaults.Metatag.MusicBrainzAutoLookup)
	assert.Equal(t, "https://musicbrainz.org/ws/2/", defaults.Metatag.MusicBrainzURL)
	assert.Equal(t, "https://k-api-brainz.furryco.de/ws/2/", defaults.Metatag.MusicBrainzMirrorURL)
	assert.Empty(t, defaults.Metatag.MusicBrainzMirrorToken)

	themeValue := reflect.ValueOf(defaults.Theme)
	themeType := themeValue.Type()
	for index := 0; index < themeValue.NumField(); index++ {
		field := themeType.Field(index)
		value := themeValue.Field(index).String()

		require.NotEmpty(t, value, "Theme.%s = empty, want a color", field.Name)
		assert.True(
			t,
			hexColorPattern.MatchString(value),
			"Theme.%s = %q, want a #RRGGBB hex color",
			field.Name,
			value,
		)
	}

	assertKeybinds := func(name string, bindings []string) {
		require.NotEmpty(t, bindings, "Keybinds.%s = empty, want at least one binding", name)

		for _, binding := range bindings {
			assert.NotEmpty(t, strings.TrimSpace(binding), "Keybinds.%s contains empty binding", name)
		}
	}

	assertKeybinds("move_left", defaults.Keybinds.MoveLeft)
	assertKeybinds("move_right", defaults.Keybinds.MoveRight)
	assertKeybinds("select", defaults.Keybinds.Select)
	assertKeybinds("quit", defaults.Keybinds.Quit)
	assertKeybinds("go_back", defaults.Keybinds.GoBack)
	assertKeybinds("change_mode", defaults.Keybinds.ChangeMode)
	assertKeybinds("toggle_onboarding", defaults.Keybinds.ToggleOnboarding)
	assertKeybinds("review_musicbrainz_proposal", defaults.Keybinds.ReviewMusicBrainzProposal)
	assertKeybinds("next_field", defaults.Keybinds.NextField)
	assertKeybinds("previous_field", defaults.Keybinds.PreviousField)
	assertKeybinds("play_pause", defaults.Keybinds.PlayPause)
	assertKeybinds("volume_up", defaults.Keybinds.VolumeUp)
	assertKeybinds("volume_down", defaults.Keybinds.VolumeDown)
	assertKeybinds("view_library", defaults.Keybinds.ViewLibrary)
	assertKeybinds("view_playlist", defaults.Keybinds.ViewPlaylist)
	assertKeybinds("view_logs", defaults.Keybinds.ViewLogs)

	assertKeybinds("open_actions", defaults.Keybinds.OpenActions)
	assertKeybinds("actions.reload_config", defaults.Keybinds.Actions.ReloadConfig)
	assertKeybinds("actions.library_stats", defaults.Keybinds.Actions.LibraryStats)
	assertKeybinds("actions.lastfm", defaults.Keybinds.Actions.Lastfm)
	assertKeybinds("actions.toggle_mute", defaults.Keybinds.Actions.ToggleMute)
	assertKeybinds("actions.metatags", defaults.Keybinds.Actions.Metatags)
}

func TestDefaultsTOMLRoundTrip(t *testing.T) {
	t.Parallel()

	data, err := DefaultsTOML()
	require.NoError(t, err)

	var got Config
	require.NoError(t, toml.Unmarshal(data, &got))

	assert.True(t, configsEqual(Defaults(), got))
}
