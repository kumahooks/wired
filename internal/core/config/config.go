// Package config handles config loading, parsing, and defaults.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const (
	configDirPermission  = 0o755
	configFilePermission = 0o644

	maxMusicBrainzAttempts = 30
)

// MetatagConfig holds the MusicBrainz endpoints, mirror token, and lookup attempts, read directly from TOML.
type MetatagConfig struct {
	MusicBrainzMaxAttempts int    `toml:"musicbrainz_max_attempts"`
	MusicBrainzAutoLookup  bool   `toml:"musicbrainz_auto_lookup"`
	MusicBrainzURL         string `toml:"musicbrainz_url"`
	MusicBrainzMirrorURL   string `toml:"musicbrainz_mirror_url"`
	MusicBrainzMirrorToken string `toml:"musicbrainz_mirror_token"`
}

// ThemeConfig holds the color palette as #RRGGBB hex strings, read directly from TOML.
type ThemeConfig struct {
	Surface                string `toml:"surface"`
	SurfaceAlt             string `toml:"surface_alt"`
	BorderPanel            string `toml:"border_panel"`
	Track                  string `toml:"track"`
	TextFaint              string `toml:"text_faint"`
	TextMuted              string `toml:"text_muted"`
	TextDim                string `toml:"text_dim"`
	TextPrimary            string `toml:"text_primary"`
	TextStrong             string `toml:"text_strong"`
	AccentDeep             string `toml:"accent_deep"`
	AccentInteractive      string `toml:"accent_interactive"`
	AccentInteractiveLight string `toml:"accent_interactive_light"`
	AccentPrompt           string `toml:"accent_prompt"`
	AccentBright           string `toml:"accent_bright"`
	AccentError            string `toml:"accent_error"`
	AccentDanger           string `toml:"accent_danger"`
}

type ActionsMapping struct {
	ReloadConfig    []string `toml:"reload_config"`
	LibraryStats    []string `toml:"library_stats"`
	Lastfm          []string `toml:"lastfm"`
	Enqueue         []string `toml:"enqueue"`
	EnqueueAndClear []string `toml:"enqueue_and_clear"`
	PopTrack        []string `toml:"pop_track"`
	RepeatMode      []string `toml:"repeat_mode"`
	PlayMode        []string `toml:"play_mode"`
	ClearPlaylist   []string `toml:"clear_playlist"`
	ToggleMute      []string `toml:"toggle_mute"`
	Metatags        []string `toml:"metatags"`
}

type KeybindMapping struct {
	MoveLeft   []string `toml:"move_left"`
	MoveRight  []string `toml:"move_right"`
	MoveUp     []string `toml:"move_up"`
	MoveDown   []string `toml:"move_down"`
	MoveTop    []string `toml:"move_top"`
	MoveBottom []string `toml:"move_bottom"`

	Select                    []string `toml:"select"`
	Quit                      []string `toml:"quit"`
	GoBack                    []string `toml:"go_back"`
	ChangeMode                []string `toml:"change_mode"`
	ToggleOnboarding          []string `toml:"toggle_onboarding"`
	ReviewMusicBrainzProposal []string `toml:"review_musicbrainz_proposal"`

	NextField     []string `toml:"next_field"`
	PreviousField []string `toml:"previous_field"`

	PlayPause       []string `toml:"play_pause"`
	PlayPauseLoaded []string `toml:"play_pause_loaded"`

	VolumeUp   []string `toml:"volume_up"`
	VolumeDown []string `toml:"volume_down"`

	ViewLibrary  []string `toml:"view_library"`
	ViewPlaylist []string `toml:"view_playlist"`
	ViewLogs     []string `toml:"view_logs"`

	OpenActions []string       `toml:"open_actions"`
	Actions     ActionsMapping `toml:"actions"`
}

type Config struct {
	Title                     string         `toml:"title"`
	ShowOnboarding            bool           `toml:"show_onboarding"`
	NerdFont                  bool           `toml:"nerd_font"`
	LibrariesPaths            []string       `toml:"libraries_paths"`
	UnsafeSecretVaultFallback bool           `toml:"unsafe_secret_vault_fallback"`
	Metatag                   MetatagConfig  `toml:"metatag"`
	Theme                     ThemeConfig    `toml:"theme"`
	Keybinds                  KeybindMapping `toml:"keybinds"`
}

// Directory returns the directory where the config file lives.
func Directory() (string, error) {
	configFilePath, err := getConfigPath()
	if err != nil {
		return "", fmt.Errorf("[config:Directory] resolve config path: %w", err)
	}

	return filepath.Dir(configFilePath), nil
}

// Load reads the config file from disk, validates it, writes the normalized values back, and prunes invalid library paths
// from the returned config. The returned bool is true when no config file existed and one was just created from defaults.
func Load() (*Config, bool, []string, error) {
	var isConfigDefaults bool = false

	configFilePath, err := getConfigPath()
	if err != nil {
		return nil, isConfigDefaults, []string{}, fmt.Errorf("[config:Load] resolve config path: %w", err)
	}

	_, err = os.Stat(configFilePath)
	if err != nil && os.IsNotExist(err) {
		if err = ensureConfigExists(configFilePath); err != nil {
			return nil, isConfigDefaults, []string{}, fmt.Errorf("[config:Load] ensure config exists: %w", err)
		}

		isConfigDefaults = true
	}

	fileData, err := os.ReadFile(configFilePath)
	if err != nil {
		return nil, isConfigDefaults, []string{}, fmt.Errorf("[config:Load] read config file: %w", err)
	}

	configData := Defaults()
	if err = toml.Unmarshal(fileData, &configData); err != nil {
		return nil, isConfigDefaults, []string{}, fmt.Errorf("[config:Load] parse config file: %w", err)
	}

	if err = configData.validateConfigValues(); err != nil {
		return nil, isConfigDefaults, []string{}, fmt.Errorf("[config:Load] validate config: %w", err)
	}

	if err = configData.Save(); err != nil {
		return nil, isConfigDefaults, []string{}, fmt.Errorf("[config:Load] persist config: %w", err)
	}

	invalidLibraryPaths := configData.getAndClearInvalidLibraryPaths()

	return &configData, isConfigDefaults, invalidLibraryPaths, nil
}

func (config *Config) validateConfigValues() error {
	var errs []error = []error{}

	nonEmptyString := func(field string, value string) {
		if trimmed := strings.Trim(value, " "); trimmed == "" {
			errs = append(errs, fmt.Errorf("[config:validateConfigValues] %s must not contain empty strings", field))
		}
	}

	nonEmptyArray := func(field string, values []string) {
		if len(values) == 0 {
			errs = append(errs, fmt.Errorf("[config:validateConfigValues] %s must have at least one binding", field))
		}

		for _, value := range values {
			nonEmptyString(field, value)
		}
	}

	hexColorPattern := regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	hexColor := func(field string, value string) {
		if !hexColorPattern.MatchString(value) {
			errs = append(
				errs,
				fmt.Errorf("[config:validateConfigValues] %s must be a #RRGGBB hex color, got %q", field, value),
			)
		}
	}

	absoluteHTTPURL := func(field string, value string) {
		if value == "" {
			errs = append(errs, fmt.Errorf("[config:validateConfigValues] %s must not be empty", field))
			return
		}

		parsedURL, err := url.Parse(value)
		if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
			errs = append(
				errs,
				fmt.Errorf(
					"[config:validateConfigValues] %s must be an absolute http or https URL, got %q",
					field,
					value,
				),
			)
		}
	}

	nonEmptyString("title", config.Title)

	if config.Metatag.MusicBrainzMaxAttempts < 1 {
		errs = append(
			errs,
			fmt.Errorf(
				"[config:validateConfigValues] metatag.musicbrainz_max_attempts must be at least 1, got %d",
				config.Metatag.MusicBrainzMaxAttempts,
			),
		)
	}
	if config.Metatag.MusicBrainzMaxAttempts > maxMusicBrainzAttempts {
		errs = append(
			errs,
			fmt.Errorf(
				"[config:validateConfigValues] metatag.musicbrainz_max_attempts must be at most %d, got %d",
				maxMusicBrainzAttempts,
				config.Metatag.MusicBrainzMaxAttempts,
			),
		)
	}

	absoluteHTTPURL("metatag.musicbrainz_url", config.Metatag.MusicBrainzURL)
	if config.Metatag.MusicBrainzMirrorURL != "" {
		absoluteHTTPURL("metatag.musicbrainz_mirror_url", config.Metatag.MusicBrainzMirrorURL)
	}

	nonEmptyArray("keybinds.move_left", config.Keybinds.MoveLeft)
	nonEmptyArray("keybinds.move_right", config.Keybinds.MoveRight)
	nonEmptyArray("keybinds.move_up", config.Keybinds.MoveUp)
	nonEmptyArray("keybinds.move_down", config.Keybinds.MoveDown)
	nonEmptyArray("keybinds.move_top", config.Keybinds.MoveTop)
	nonEmptyArray("keybinds.move_bottom", config.Keybinds.MoveBottom)

	nonEmptyArray("keybinds.select", config.Keybinds.Select)
	nonEmptyArray("keybinds.quit", config.Keybinds.Quit)
	nonEmptyArray("keybinds.go_back", config.Keybinds.GoBack)
	nonEmptyArray("keybinds.change_mode", config.Keybinds.ChangeMode)
	nonEmptyArray("keybinds.toggle_onboarding", config.Keybinds.ToggleOnboarding)
	nonEmptyArray("keybinds.review_musicbrainz_proposal", config.Keybinds.ReviewMusicBrainzProposal)
	nonEmptyArray("keybinds.next_field", config.Keybinds.NextField)
	nonEmptyArray("keybinds.previous_field", config.Keybinds.PreviousField)

	nonEmptyArray("keybinds.play_pause", config.Keybinds.PlayPause)
	nonEmptyArray("keybinds.play_pause_loaded", config.Keybinds.PlayPauseLoaded)

	nonEmptyArray("keybinds.volume_up", config.Keybinds.VolumeUp)
	nonEmptyArray("keybinds.volume_down", config.Keybinds.VolumeDown)

	nonEmptyArray("keybinds.actions.reload_config", config.Keybinds.Actions.ReloadConfig)
	nonEmptyArray("keybinds.actions.library_stats", config.Keybinds.Actions.LibraryStats)
	nonEmptyArray("keybinds.actions.lastfm", config.Keybinds.Actions.Lastfm)
	nonEmptyArray("keybinds.actions.enqueue", config.Keybinds.Actions.Enqueue)
	nonEmptyArray("keybinds.actions.enqueue_and_clear", config.Keybinds.Actions.EnqueueAndClear)
	nonEmptyArray("keybinds.actions.pop_track", config.Keybinds.Actions.PopTrack)
	nonEmptyArray("keybinds.actions.repeat_mode", config.Keybinds.Actions.RepeatMode)
	nonEmptyArray("keybinds.actions.play_mode", config.Keybinds.Actions.PlayMode)
	nonEmptyArray("keybinds.actions.clear_playlist", config.Keybinds.Actions.ClearPlaylist)
	nonEmptyArray("keybinds.actions.toggle_mute", config.Keybinds.Actions.ToggleMute)
	nonEmptyArray("keybinds.actions.metatags", config.Keybinds.Actions.Metatags)

	nonEmptyArray("keybinds.view_library", config.Keybinds.ViewLibrary)
	nonEmptyArray("keybinds.view_playlist", config.Keybinds.ViewPlaylist)
	nonEmptyArray("keybinds.view_logs", config.Keybinds.ViewLogs)

	nonEmptyArray("keybinds.open_actions", config.Keybinds.OpenActions)

	hexColor("theme.surface", config.Theme.Surface)
	hexColor("theme.surface_alt", config.Theme.SurfaceAlt)
	hexColor("theme.border_panel", config.Theme.BorderPanel)
	hexColor("theme.track", config.Theme.Track)
	hexColor("theme.text_faint", config.Theme.TextFaint)
	hexColor("theme.text_muted", config.Theme.TextMuted)
	hexColor("theme.text_dim", config.Theme.TextDim)
	hexColor("theme.text_primary", config.Theme.TextPrimary)
	hexColor("theme.text_strong", config.Theme.TextStrong)
	hexColor("theme.accent_deep", config.Theme.AccentDeep)
	hexColor("theme.accent_interactive", config.Theme.AccentInteractive)
	hexColor("theme.accent_interactive_light", config.Theme.AccentInteractiveLight)
	hexColor("theme.accent_prompt", config.Theme.AccentPrompt)
	hexColor("theme.accent_bright", config.Theme.AccentBright)
	hexColor("theme.accent_error", config.Theme.AccentError)
	hexColor("theme.accent_danger", config.Theme.AccentDanger)

	return errors.Join(errs...)
}

func (config *Config) getAndClearInvalidLibraryPaths() []string {
	var invalidPaths []string = []string{}
	var validPaths []string = []string{}

	for _, path := range config.LibrariesPaths {
		expandedPath := expandPath(path)

		info, err := os.Stat(expandedPath)
		if err == nil && info.IsDir() {
			validPaths = append(validPaths, expandedPath)
			continue
		}

		invalidPaths = append(invalidPaths, expandedPath)
	}

	config.LibrariesPaths = validPaths

	return invalidPaths
}

// Save persists the config's values into the user's config file.
func (config *Config) Save() error {
	configFilePath, err := getConfigPath()
	if err != nil {
		return fmt.Errorf("[config:Save] resolve config path: %w", err)
	}

	configData, err := toml.Marshal(config)
	if err != nil {
		return fmt.Errorf("[config:Save] marshal config: %w", err)
	}

	if err = os.WriteFile(configFilePath, configData, configFilePermission); err != nil {
		return fmt.Errorf("[config:Save] write config file: %w", err)
	}

	return nil
}

func getConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("[config:getConfigPath] user config dir: %w", err)
	}

	return filepath.Join(dir, "wire_d", "config.toml"), nil
}

func ensureConfigExists(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), configDirPermission); err != nil {
		return fmt.Errorf("[config:ensureConfigExists] create config dir: %w", err)
	}

	defaultsByteData, err := DefaultsTOML()
	if err != nil {
		return fmt.Errorf("[config:ensureConfigExists] marshal defaults: %w", err)
	}

	if err = os.WriteFile(path, defaultsByteData, configFilePermission); err != nil {
		return fmt.Errorf("[config:ensureConfigExists] write default config: %w", err)
	}

	return nil
}

func expandPath(path string) string {
	if !strings.HasPrefix(path, "~/") {
		return path
	}

	homePath, err := os.UserHomeDir()
	if err != nil || homePath == "" {
		if homeEnvironment := os.Getenv("HOME"); homeEnvironment != "" {
			homePath = homeEnvironment
		} else {
			return path
		}
	}

	return filepath.Join(homePath, path[2:])
}
