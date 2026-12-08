# Changelog

All notable changes to openDitto are documented here. Format follows
[Keep a Changelog](https://keepachangelog.com/); versions follow [SemVer](https://semver.org/).

## [Unreleased]

## [0.5.0] - 2026-12-08
### Added
- Linux release: tagged releases now ship `.deb`, `.rpm` and `.tar.gz` + `install.sh` (per-user install to `~/.local`) for amd64 and arm64. Packages depend on GTK 3 only (no WebKitGTK; the app shows no web content).
- CI: Linux job runs the tests, builds the packages and installs the `.deb` on Ubuntu to check its dependencies; replaces the cross-compile-only job.

## [0.4.0] - 2026-12-08

### Added
- macOS release: tagged releases now also ship `openditto-<ver>.dmg` (universal, ad hoc signed, not notarized); CI also tests and builds on macOS. The in-app update check now links the installer for the running platform (`.dmg` on macOS, `setup-*.exe` on Windows, Release page elsewhere).
- Multi-select paste: hold `Shift` + `Up`/`Down` to extend a contiguous selection in the panel (anchor + cursor range, highlighted rows, footer shows the selected count); `Enter` merges the selected texts with platform line endings (CRLF on Windows) and pastes them in one go. Plain arrows or `Esc` leave multi-select; image/file-only entries without text are skipped.
- Release workflow: optional SignPath Foundation signing path (free OSS code signing; enabled via `SIGNPATH_API_TOKEN` secret + `SIGNPATH_*` repository variables), with the unsigned artifact uploaded, signed, and repackaged automatically.
- `docs/code-signing.md`: bilingual guide for applying to SignPath Foundation and enabling signing after approval; own-PFX `signtool` path kept as fallback (now also signs `Sqlitecore.dll`).

## [0.3.0] - 2026-12-04

### Added
- In-app update check against GitHub Releases (`internal/update`, pure Go): tray "Check for updates…", Settings button, and optional startup check (default on). Offers to open the Release page; never silently replaces the running binary.
- GitHub Actions CI: `go test ./...` + Windows executable artifact on push/PR; linux/darwin cross-compile matrix.
- GitHub Actions Release: on `v*` tag, `go tool mygo build` (auto-downloads NSIS), portable zip, notes extracted from CHANGELOG, optional signtool code-signing step gated by secrets, publishes the Release.

### Changed
- Roadmap split: M4a (CI + release automation + update check) done; M4b (signing certificate, silent auto-update install, encrypted sync) pending.

## [0.2.0] - 2026-12-04

### Added
- Tags / groups: `Ctrl+T` inline tag editor, `#tag` search filter combinable with text/pinyin queries; `tags` column with automatic migration.
- Ignore rules: case-insensitive substring rules in Settings (new tab) with inline help and examples; matching content is never recorded.
- Restore clipboard after paste (Settings toggle, default on): snapshots prior multi-format content and writes it back after the paste.
- Settings reorganized into three tabs (General / Shortcuts / Ignore rules), each independently scrollable.
- Cross-platform simulated paste without cgo: macOS `osascript`, Linux `xdotool` (X11) / `wtype` (Wayland).
- MIT LICENSE, contributor guide, badges and install/usage documentation in both READMEs.

### Fixed
- Mixed-DPI multi-monitor wake: the panel no longer shows a stretched, wrong-proportion first frame. When the target monitor's scale differs, the panel is recreated directly on that monitor (created at target DPI, cloaked until first frame); same-scale moves use a single atomic `SetBounds`.

## [0.1.0] - 2026-11

### Added
- Windows MVP: clipboard watch → SQLite history → search → paste main path, multi-format (text/HTML/PNG/file list) preserved.
- Frameless frosted-glass quick panel on the active window's monitor; auto-hide on focus loss; forced foreground activation.
- Quick paste hotkeys `Ctrl+Alt+1`…`9`/`0` with per-slot record/disable and digit badges.
- Pinyin search (full pinyin + initials, polyphonic-aware).
- Pin / delete / capacity trimming; image thumbnails; localized relative times and usage counts.
- Localization: Simplified Chinese / English / follow system, live switching.
- Tray icon, launch at login, single instance, graceful `--quit`.
- Configurable main hotkey with conflict detection.
- Brand logo (pure-Go rasterizer) embedded in window/taskbar/tray and installer.
- NSIS installer + portable zip release assets.

[0.5.0]: https://github.com/xuejike/openditto/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/xuejike/openditto/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/xuejike/openditto/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/xuejike/openditto/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/xuejike/openditto/releases/tag/v0.1.0