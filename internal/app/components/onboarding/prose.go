package onboarding

import (
	"path/filepath"
	"regexp"
	"strings"

	"wired/internal/core/config"
)

// proseTokenPattern matches an inline token of the form "{kind:content}".
var proseTokenPattern = regexp.MustCompile(`\{([a-z_]+):([^}]*)\}`)

// renderProse resolves the inline tokens in the prose body into styled text.
func (model *Model) renderProse(prose string) string {
	var builder strings.Builder

	lastIndex := 0
	for _, match := range proseTokenPattern.FindAllStringSubmatchIndex(prose, -1) {
		builder.WriteString(model.renderPlainProse(prose[lastIndex:match[0]]))

		kind := prose[match[2]:match[3]]
		content := prose[match[4]:match[5]]
		builder.WriteString(model.renderProseToken(kind, content))

		lastIndex = match[1]
	}

	builder.WriteString(model.renderPlainProse(prose[lastIndex:]))

	return builder.String()
}

// renderPlainProse styles a plain prose run line by line. Styling a multi-line run at once pads its blank lines to the
// run's widest line, shifting whatever token follows the newline.
func (model *Model) renderPlainProse(run string) string {
	lines := strings.Split(run, "\n")
	for index, line := range lines {
		if line == "" {
			continue
		}

		lines[index] = model.style.text.Render(line)
	}

	return strings.Join(lines, "\n")
}

// renderProseToken renders one prose token, falling back to its literal form when the kind or name is unknown.
func (model *Model) renderProseToken(kind string, content string) string {
	switch kind {
	case "key":
		if keyLabel, known := model.keyLabel(content); known {
			return model.style.key.Render(keyLabel)
		}
	case "path":
		if content == "config" {
			return model.style.accent.Render(model.configPath)
		}
	case "accent":
		return model.style.accent.Render(content)
	}

	return model.style.text.Render("{" + kind + ":" + content + "}")
}

// keyLabel resolves a config binding name to its primary key.
func (model *Model) keyLabel(bindingName string) (string, bool) {
	switch bindingName {
	case "move_left":
		return model.keyMap.MoveLeft.Help().Key, true
	case "move_right":
		return model.keyMap.MoveRight.Help().Key, true
	case "move_up":
		return model.keyMap.MoveUp.Help().Key, true
	case "move_down":
		return model.keyMap.MoveDown.Help().Key, true
	case "move_top":
		return model.keyMap.MoveTop.Help().Key, true
	case "move_bottom":
		return model.keyMap.MoveBottom.Help().Key, true
	case "select":
		return model.keyMap.Select.Help().Key, true
	case "quit":
		return model.keyMap.Quit.Help().Key, true
	case "go_back":
		return model.keyMap.GoBack.Help().Key, true
	case "change_mode":
		return model.keyMap.ChangeMode.Help().Key, true
	case "toggle_onboarding":
		return model.keyMap.ToggleOnboarding.Help().Key, true
	case "play_pause":
		return model.keyMap.PlayPause.Help().Key, true
	case "play_pause_loaded":
		return model.keyMap.PlayPauseLoaded.Help().Key, true
	case "volume_up":
		return model.keyMap.VolumeUp.Help().Key, true
	case "volume_down":
		return model.keyMap.VolumeDown.Help().Key, true
	case "view_library":
		return model.keyMap.ViewLibrary.Help().Key, true
	case "view_playlist":
		return model.keyMap.ViewPlaylist.Help().Key, true
	case "open_actions":
		return model.keyMap.OpenActions.Help().Key, true
	case "reload_config":
		return model.keyMap.Actions.ReloadConfig.Help().Key, true
	case "library_stats":
		return model.keyMap.Actions.LibraryStats.Help().Key, true
	case "lastfm":
		return model.keyMap.Actions.Lastfm.Help().Key, true
	case "enqueue":
		return model.keyMap.Actions.Enqueue.Help().Key, true
	case "enqueue_and_clear":
		return model.keyMap.Actions.EnqueueAndClear.Help().Key, true
	case "pop_track":
		return model.keyMap.Actions.PopTrack.Help().Key, true
	case "repeat_mode":
		return model.keyMap.Actions.RepeatMode.Help().Key, true
	case "play_mode":
		return model.keyMap.Actions.PlayMode.Help().Key, true
	case "clear_playlist":
		return model.keyMap.Actions.ClearPlaylist.Help().Key, true
	case "toggle_mute":
		return model.keyMap.Actions.ToggleMute.Help().Key, true
	}

	return "", false
}

// resolvedConfigPath resolves the user's config file path, falling back to the relative name.
func resolvedConfigPath() string {
	configDirectory, err := config.Directory()
	if err != nil {
		return "wire_d/config.toml"
	}

	return filepath.Join(configDirectory, "config.toml")
}
