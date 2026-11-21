Wire(d)
============
A minimalistic, opionated, keyboard-driven music player for your terminal.

Why?
============
Despite my efforts, I've not found a TUI music player exactly how I wanted it to be. So why not do it myself?
The goal is to be extremely simple, minimalistic, and have the following features:
- viewing of song files given a set of directories
- separation between albums and artists
- visualization of an album or song image
- vim motions
- config as a file first and foremost
- last.fm scrobble support
- personal radio server support
- system agnostic

Terminal font
============
The interface uses [Nerd Fonts](https://www.nerdfonts.com/) glyphs for icons. Install a Nerd Fonts 3.x patched font (the reference is `JetBrainsMono Nerd Font Mono`) and select it in your terminal emulator.

If you do not have a Nerd Font, set `nerd_font = false` in the `config.toml` under the `wire_d` user config directory. Icons then will fall back to plain ASCII.

