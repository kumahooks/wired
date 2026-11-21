package onboarding

// page is one onboarding section.
type page struct {
	title    string // the section title, rendered below the card title.
	subtitle string // the section subtitle, rendered next to the title.
	body     string // the prose, with inline tokens.
}

// onboardingPages is the ordered onboarding pages.
var onboardingPages = []page{
	{
		title:    "the screens",
		subtitle: "library, playlist, and the footer",
		body: `wire(d) has two screens: {accent:library} and {accent:playlist}.

{key:view_library} for the library, {key:view_playlist} for the playlist. both work from either screen, as long as no card is open.

the bar at the bottom always shows the mode, the playing track, the volume, and the app name. the line above it fills with progress while a track plays.

{key:quit} quits. {key:toggle_onboarding} opens or closes this card at any time.`,
	},
	{
		title:    "config and startup",
		subtitle: "one file, everything you need",
		body: `wire(d) is config-first: one toml file at {path:config}, written with defaults on the first run.

edit it for library paths, theme, keybinds, and flags. {key:open_actions} then {key:reload_config} applies changes without a restart.

startup loads the config, reads the cache, and probes the secret store. a broken config or an empty cache lands you on the initialization screen, which shows the log and its buttons.`,
	},
	{
		title:    "actions",
		subtitle: "basically whichkey",
		body: `{key:open_actions} opens the actions card, essentially a combo key for commands from the current screen context. {key:go_back} closes it.

the commands follow the screen: the library offers queueing, the playlist offers queue management and play modes, and both carry config, stats, and last.fm.`,
	},
	{
		title:    "library stats",
		subtitle: "listening stats and file scanning",
		body: `open it with {key:open_actions} then {key:library_stats}.

this is where the library is built. {accent:scan library (full)} walks every path, reads the tags, and rewrites the cache. {accent:scan library (new only)} adds only uncached files.

startup never scans new files. on a fresh install you should start here, once you configured the library paths in the config.`,
	},
	{
		title:    "last.fm",
		subtitle: "now playing and scrobbles",
		body: `open it with {key:open_actions} then {key:lastfm}.

press {accent:authenticate} to start the authorization flow. approve it and wire(d) picks up the session.

every confirmed play sends a now-playing update.

the session lives in your secret store. {accent:clear session} forgets it. no store means no session unless the unsafe fallback is set to true in config.`,
	},
	{
		title:    "library",
		subtitle: "artists, albums, tracks",
		body: `the library is two cards. the left lists {accent:artists}, the right shows the albums of the selected artist. {key:change_mode} switches the left card to a flat {accent:albums} list.

press {key:open_actions} then {key:enqueue} to queue what is under the cursor. artists queue their albums, albums their tracks, tracks themselves.`,
	},
	{
		title:    "playlist",
		subtitle: "the queue, in order",
		body: `the playlist queue is an ordered list of tracks, rendered as a table.

{key:play_pause} plays or pauses the selected track, {key:play_pause_loaded} the loaded track.

from the actions card: {key:pop_track} pops the cursor, {key:repeat_mode} toggles repeat, {key:play_mode} cycles sequential, shuffle, and single, {key:clear_playlist} empties the queue.

{key:volume_up}/{key:volume_down} change the volume. {key:open_actions} then {key:toggle_mute} mutes.`,
	},
}
