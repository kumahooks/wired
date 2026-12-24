Completely unorganized and without a deep thought behind.

- [X] Leader key to trigger commands similar to nvim?
- [X] Initialization screen supports j/k to move up/down the log lines.
- [X] Metatag parsing of audio files.
- [X] Organization and definitions of albums and music, based on the retrieved metatag.
- [X] Cache of previously scanned files.
- [X] "Scan new files" action: appends any newly found files to the existing cache instead of a full rescan.
- [X] Dialog on the screen which *can* trigger actions depending on user's response.
- [X] Decide what cards to show on librarystats depending on window size.
- [X] Refactor `assertSnapshot` and the `-update` golden flag into shared `testutil`.
- [X] Notification system to send messages to the user. (especially useful for debugging)
- [X] View: Application layout design.
	- [X] A bottom bar with the current state of the app would make sense.
- [X] View: Library.
	- [X] View: Currently selected album.
	- [X] View: Currently selected artist.
	- [X] Introduce complex tag visualization in wiretag (to view cover art etc).
- [X] View: Playlist.
	- [X] Playing system with playlist, queue, stats, etc.
- [X] Last.fm scrobbling.
	- [X] Auth
	- [X] Now Playing
	- [X] Scrobble
- [X] Notifications should push older notifications as new ones are pushed.
- [X] Add trailing lines to the currently played track in the footer. Fix the rendering of the footer to never be pushed right in case width is not enough.
- [X] Playlist: "length" and "format" header columns should be smaller AND change dynamically depending on window size.
- [X] Dedicated logger purely for the file discovery/parsing pipeline (parse errors are currently swallowed and nothing is logged).
	- [X] Maybe it's better to have a dedicated logger service as a core to be used in many different places?
- [ ] View: Files Metatag
	- [X] Initial screen to view the selected track metatag.
	- [X] Introduce edition in CGO bindings for wiretag.
	- [X] Manual edit of the track metatag.
	- [ ] Validation on playing a song using musicbrainz. Gives the user an option to overwrite the metatag.
		- [X] API Implementation
		- [X] Retry
		- [X] Tests
		- [X] Automatically requesting tags upon playing a song
		- [X] Should research possibility of hosting a mirror of MusicBrainz at meryl.moe?
		- [ ] Batch MusicBrainz edit by Album (find every album track tags by MusicBrainz API and user accepts one by one)

===

- [ ] Introduce more vim motions to browse through library and playlist views.
- [ ] Revisit the idea of using SQLite instead of JSON for the cache.
- [ ] Playback: formats without a pure-Go decoder (m4a, aac, opus, wma, alac, ape, etc.) are rejected with a notification. Long term, bind libmpv for full codec coverage and an established playback engine.
- [ ] Playback: gapless queue transitions (preloaded next track streamed in the same audio buffer).
- [ ] View: Visualizer.
	- [ ] Spectrum/waveform visualizer.
- [ ] Radio integration.
- [ ] Code: improve comments, as some of them are starting to repeat stuff we should now expect as "pattern". See handlers.go and messages.go
- [ ] Librarystats dump to a file.
- [ ] Once views are done and a PoC of the application is finished, it's important to revisit the UI/UX.

? - Maybe this is a bad idea. Needs more thought.

