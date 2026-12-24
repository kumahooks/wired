package config

import "github.com/pelletier/go-toml/v2"

func Defaults() Config {
	return Config{
		Title:                     "wire_d",
		ShowOnboarding:            true,
		NerdFont:                  true,
		LibrariesPaths:            []string{},
		UnsafeSecretVaultFallback: false,
		Metatag: MetatagConfig{
			MusicBrainzMaxAttempts: 5,
			MusicBrainzAutoLookup:  true,
			MusicBrainzURL:         "https://musicbrainz.org/ws/2/",
			MusicBrainzMirrorURL:   "https://k-api-brainz.furryco.de/ws/2/",
			MusicBrainzMirrorToken: "",
		},
		Theme: ThemeConfig{
			Surface:                "#0d0d0d",
			SurfaceAlt:             "#111111",
			BorderPanel:            "#2a2a2a",
			Track:                  "#4a4a4a",
			TextFaint:              "#787878",
			TextMuted:              "#868686",
			TextDim:                "#9c9c9c",
			TextPrimary:            "#cec7b2",
			TextStrong:             "#ffffff",
			AccentDeep:             "#ad7084",
			AccentInteractive:      "#b8748a",
			AccentInteractiveLight: "#b8788c",
			AccentPrompt:           "#b90074",
			AccentBright:           "#d94ea0",
			AccentError:            "#f42424",
			AccentDanger:           "#ff6b6b",
		},
		Keybinds: KeybindMapping{
			MoveLeft:   []string{"h", "left"},
			MoveRight:  []string{"l", "right"},
			MoveUp:     []string{"k", "up"},
			MoveDown:   []string{"j", "down"},
			MoveTop:    []string{"g"},
			MoveBottom: []string{"G"},

			Select:                    []string{"enter"},
			Quit:                      []string{"ctrl+d"},
			GoBack:                    []string{"escape"},
			ChangeMode:                []string{"tab"},
			ToggleOnboarding:          []string{"f12"},
			ReviewMusicBrainzProposal: []string{"f9"},

			NextField:     []string{"tab"},
			PreviousField: []string{"shift+tab"},

			PlayPause:       []string{"p"},
			PlayPauseLoaded: []string{"P"},

			VolumeUp:   []string{"+"},
			VolumeDown: []string{"-"},

			ViewLibrary:  []string{"1"},
			ViewPlaylist: []string{"2"},
			ViewLogs:     []string{"0"},

			OpenActions: []string{"space"},
			Actions: ActionsMapping{
				ReloadConfig:    []string{"R"},
				LibraryStats:    []string{"s"},
				Lastfm:          []string{"l"},
				Enqueue:         []string{"p"},
				EnqueueAndClear: []string{"P"},
				PopTrack:        []string{"x"},
				RepeatMode:      []string{"r"},
				PlayMode:        []string{"m"},
				ClearPlaylist:   []string{"X"},
				ToggleMute:      []string{"v"},
				Metatags:        []string{"V"},
			},
		},
	}
}

func DefaultsTOML() ([]byte, error) {
	return toml.Marshal(Defaults())
}
