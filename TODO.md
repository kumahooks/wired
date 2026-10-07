Completely unorganized and without a deep thought behind.

- [x] Leader key to trigger commands similar to nvim?
- [x] Initialization screen supports j/k to move up/down the log lines.
- [X] Metatag parsing of audio files.
- [X] Organization and definitions of albums and music, based on the retrieved metatag.
- [X] Cache of previously scanned files.
- [X] "Scan new files" action: appends any newly found files to the existing cache instead of a full rescan.
- [X] Dialog on the screen which *can* trigger actions depending on user's response.
- [x] Decide what cards to show on librarystats depending on window size.
- [x] Refactor `assertSnapshot` and the `-update` golden flag into shared `testutil`.
- [x] Notification system to send messages to the user. (especially useful for debugging)
- [ ] View: Application layout design.
	- [X] A bottom bar with the current state of the app would make sense.
- [X] View: Library.
	- [X] View: Currently selected album.
	- [X] View: Currently selected artist.
- [ ] View: Playlist.
	- [ ] View: Currently playing track visualization, including spectrum, cover if any, lyrics if any.
	- [ ] Introduce complex tag visualization in wiretag (to view cover art etc).
	- [X] Playing system with playlist, queue, stats, etc.
- [ ] Revisit the idea of using SQLite instead of JSON for the cache.
- [ ] Playback: formats without a pure-Go decoder (m4a, aac, opus, wma, alac, ape, etc.) are rejected with a notification. Long term, bind libmpv for full codec coverage and an established playback engine.
- [ ] Playback: gapless queue transitions (preloaded next track streamed in the same audio buffer).
- [ ] Playback: spectrum/waveform visualizer from a tap streamer in the beep chain, or from libmpv once bound.
- [X] Last.fm scrobbling.
	- [X] Auth
	- [X] Now Playing
	- [X] Scrobble
- [ ] Radio integration.
- [ ] Metatag editing
	- [ ] Introduce edition in CGO bindings for wiretag.
	- [ ] In librarystats view.
	- [ ] Validation on playing a song using musicbrainz. Gives the user an option to overwrite the metatag.
- [ ] Librarystats dump to a file.
- [ ] Dedicated logger purely for the file discovery/parsing pipeline (parse errors are currently swallowed and nothing is logged).
	- [ ] Maybe it's better to have a dedicated logger service as a core to be used in many different places?
- [ ] Once views are done and a PoC of the application is finished, it's important to revisit the UI/UX.
- [X] Notifications should push older notifications as new ones are pushed.
- [X] Add trailing lines to the currently played track in the footer. Fix the rendering of the footer to never be pushed right in case width is not enough.
- [X] Playlist: "length" and "format" header columns should be smaller AND change dynamically depending on window size.

? - Maybe this is a bad idea. Needs more thought.

