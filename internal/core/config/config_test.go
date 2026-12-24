package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpandPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "tilde expands to home",
			path: "~/music",
			want: filepath.Join(home, "music"),
		},
		{
			name: "non-tilde returns as-is",
			path: "/var/lib/music",
			want: "/var/lib/music",
		},
		{
			name: "relative path returns as-is",
			path: "relative/path",
			want: "relative/path",
		},
		{
			name: "tilde-only stays as separator check",
			path: "~/",
			want: home,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := expandPath(test.path)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestExpandPathEmptyHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")

	got := expandPath("~/music")
	assert.Equal(t, "~/music", got, "expandPath with empty home should return path unchanged")
}

func TestValidateConfigValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		config    Config
		wantError string
	}{
		{
			name:   "defaults pass",
			config: Defaults(),
		},
		{
			name: "empty title fails",
			config: func() Config {
				config := Defaults()
				config.Title = "  "
				return config
			}(),
			wantError: "title must not contain empty strings",
		},
		{
			name: "empty move_left fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.MoveLeft = []string{}
				return config
			}(),
			wantError: "keybinds.move_left must have at least one binding",
		},
		{
			name: "empty move_right fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.MoveRight = []string{}
				return config
			}(),
			wantError: "keybinds.move_right must have at least one binding",
		},
		{
			name: "empty select fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.Select = []string{}
				return config
			}(),
			wantError: "keybinds.select must have at least one binding",
		},
		{
			name: "empty quit fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.Quit = []string{}
				return config
			}(),
			wantError: "keybinds.quit must have at least one binding",
		},
		{
			name: "empty go_back fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.GoBack = []string{}
				return config
			}(),
			wantError: "keybinds.go_back must have at least one binding",
		},
		{
			name: "empty open_actions fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.OpenActions = []string{}
				return config
			}(),
			wantError: "keybinds.open_actions must have at least one binding",
		},
		{
			name: "empty change_mode fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.ChangeMode = []string{}
				return config
			}(),
			wantError: "keybinds.change_mode must have at least one binding",
		},
		{
			name: "empty toggle_onboarding fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.ToggleOnboarding = []string{}
				return config
			}(),
			wantError: "keybinds.toggle_onboarding must have at least one binding",
		},
		{
			name: "empty review_musicbrainz_proposal fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.ReviewMusicBrainzProposal = []string{}
				return config
			}(),
			wantError: "keybinds.review_musicbrainz_proposal must have at least one binding",
		},
		{
			name: "empty next_field fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.NextField = []string{}
				return config
			}(),
			wantError: "keybinds.next_field must have at least one binding",
		},
		{
			name: "empty previous_field fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.PreviousField = []string{}
				return config
			}(),
			wantError: "keybinds.previous_field must have at least one binding",
		},
		{
			name: "empty play_pause fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.PlayPause = []string{}
				return config
			}(),
			wantError: "keybinds.play_pause must have at least one binding",
		},
		{
			name: "empty view_library fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.ViewLibrary = []string{}
				return config
			}(),
			wantError: "keybinds.view_library must have at least one binding",
		},
		{
			name: "empty view_playlist fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.ViewPlaylist = []string{}
				return config
			}(),
			wantError: "keybinds.view_playlist must have at least one binding",
		},
		{
			name: "empty view_logs fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.ViewLogs = []string{}
				return config
			}(),
			wantError: "keybinds.view_logs must have at least one binding",
		},
		{
			name: "empty actions.library_stats fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.Actions.LibraryStats = []string{}
				return config
			}(),
			wantError: "keybinds.actions.library_stats must have at least one binding",
		},
		{
			name: "empty actions.lastfm fails",
			config: func() Config {
				config := Defaults()
				config.Keybinds.Actions.Lastfm = []string{}
				return config
			}(),
			wantError: "keybinds.actions.lastfm must have at least one binding",
		},
		{
			name: "empty surface color fails",
			config: func() Config {
				config := Defaults()
				config.Theme.Surface = ""
				return config
			}(),
			wantError: "theme.surface must be a #RRGGBB hex color",
		},
		{
			name: "zero musicbrainz_max_attempts fails",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzMaxAttempts = 0
				return config
			}(),
			wantError: "metatag.musicbrainz_max_attempts must be at least 1",
		},
		{
			name: "excessive musicbrainz_max_attempts fails",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzMaxAttempts = maxMusicBrainzAttempts + 1
				return config
			}(),
			wantError: "metatag.musicbrainz_max_attempts must be at most 30",
		},
		{
			name: "empty musicbrainz_url fails",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzURL = ""
				return config
			}(),
			wantError: "metatag.musicbrainz_url must not be empty",
		},
		{
			name: "relative musicbrainz_url fails",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzURL = "/ws/2/"
				return config
			}(),
			wantError: "metatag.musicbrainz_url must be an absolute http or https URL",
		},
		{
			name: "unsupported musicbrainz_url scheme fails",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzURL = "ftp://musicbrainz.example/ws/2/"
				return config
			}(),
			wantError: "metatag.musicbrainz_url must be an absolute http or https URL",
		},
		{
			name: "musicbrainz_url without host fails",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzURL = "https:///ws/2/"
				return config
			}(),
			wantError: "metatag.musicbrainz_url must be an absolute http or https URL",
		},
		{
			name: "malformed musicbrainz_mirror_url fails",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzMirrorURL = "mirror.example/ws/2/"
				return config
			}(),
			wantError: "metatag.musicbrainz_mirror_url must be an absolute http or https URL",
		},
		{
			name: "empty musicbrainz_mirror_url disables mirror",
			config: func() Config {
				config := Defaults()
				config.Metatag.MusicBrainzMirrorURL = ""
				return config
			}(),
		},
		{
			name: "malformed accent_error fails",
			config: func() Config {
				config := Defaults()
				config.Theme.AccentError = "not-a-color"
				return config
			}(),
			wantError: "theme.accent_error must be a #RRGGBB hex color",
		},
		{
			name: "malformed text_strong fails",
			config: func() Config {
				config := Defaults()
				config.Theme.TextStrong = "not-a-color"
				return config
			}(),
			wantError: "theme.text_strong must be a #RRGGBB hex color",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := test.config.validateConfigValues()
			switch {
			case test.wantError == "":
				require.NoError(t, err)
			case test.wantError != "":
				require.Error(t, err)
				assert.Contains(t, err.Error(), test.wantError)
			}
		})
	}
}

func TestValidateConfigValuesMultipleErrorsJoined(t *testing.T) {
	t.Parallel()

	config := Defaults()
	config.Title = ""
	config.Theme.Surface = "bad"
	config.Keybinds.Quit = []string{}
	config.Keybinds.ChangeMode = []string{}
	config.Keybinds.PlayPause = []string{}

	err := config.validateConfigValues()
	require.Error(t, err)

	joined := err.Error()
	for _, want := range []string{
		"title must not contain empty strings",
		"theme.surface must be a #RRGGBB hex color",
		"keybinds.quit must have at least one binding",
		"keybinds.change_mode must have at least one binding",
		"keybinds.play_pause must have at least one binding",
	} {
		assert.Contains(t, joined, want)
	}
}

func TestClearInvalidLibraryPaths(t *testing.T) {
	t.Parallel()

	realDir := t.TempDir()
	nestedFile := filepath.Join(t.TempDir(), "not-a-dir")
	require.NoError(t, os.WriteFile(nestedFile, []byte("file"), 0o644))

	config := Config{
		LibrariesPaths: []string{
			realDir,
			"/this/path/does/not/exist",
			nestedFile,
		},
	}

	invalidPaths := config.getAndClearInvalidLibraryPaths()

	assert.Equal(t, []string{"/this/path/does/not/exist", nestedFile}, invalidPaths)
	assert.Equal(t, []string{realDir}, config.LibrariesPaths)
}

func TestEnsureConfigExists(t *testing.T) {
	t.Parallel()

	configDir := t.TempDir()
	configPath := filepath.Join(configDir, "wire_d", "config.toml")

	require.NoError(t, ensureConfigExists(configPath))

	dirInfo, err := os.Stat(filepath.Dir(configPath))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(configDirPermission), dirInfo.Mode().Perm())

	fileInfo, err := os.Stat(configPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(configFilePermission), fileInfo.Mode().Perm())

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var got Config
	require.NoError(t, toml.Unmarshal(data, &got))
	assert.True(t, configsEqual(Defaults(), got))
}

func TestSave(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)

	// Save does not mkdir, it's Load that does that via ensureConfigExists.
	require.NoError(t, os.MkdirAll(filepath.Join(configRoot, "wire_d"), configDirPermission))

	config := Defaults()
	config.ShowOnboarding = false
	config.LibrariesPaths = []string{"/tmp/library"}
	config.Metatag.MusicBrainzMaxAttempts = 7

	require.NoError(t, config.Save())

	configPath, err := getConfigPath()
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var got Config
	require.NoError(t, toml.Unmarshal(data, &got))

	// LibrariesPaths may come back nil after the round-trip.
	assert.True(t, configsEqual(config, got))
}

func TestGetConfigPath(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)

	got, err := getConfigPath()
	require.NoError(t, err)

	wantSuffix := filepath.Join("wire_d", "config.toml")
	assert.True(t, strings.HasSuffix(got, wantSuffix), "getConfigPath = %q, want suffix %q", got, wantSuffix)
}

func TestDirectory(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)

	got, err := Directory()
	require.NoError(t, err)

	assert.Equal(t, filepath.Join(configRoot, "wire_d"), got)
}

func TestLoadPreservesMetatagConfig(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)

	require.NoError(t, os.MkdirAll(filepath.Join(configRoot, "wire_d"), configDirPermission))

	config := Defaults()
	config.Metatag.MusicBrainzMaxAttempts = 7
	config.Metatag.MusicBrainzURL = "https://musicbrainz.example/ws/2/"
	config.Metatag.MusicBrainzMirrorURL = "https://mirror.example/ws/2/"
	config.Metatag.MusicBrainzMirrorToken = "configured-token"
	config.Metatag.MusicBrainzAutoLookup = false
	require.NoError(t, config.Save())

	loaded, _, _, err := Load()
	require.NoError(t, err)
	assert.Equal(t, config.Metatag, loaded.Metatag)
}
