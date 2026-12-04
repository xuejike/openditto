# openDitto

**English** | [简体中文](README.zh-CN.md)

<img src="resources/logo.png" alt="openDitto logo" width="96">

A cross-platform clipboard manager written in Go, in the spirit of the classic Windows tool Ditto.
**Pure Go, zero cgo**: built on the [MyGo](https://github.com/egoist/mygo) native UI framework (GPU-rendered, no WebView) and the [Onevra](https://github.com/oneo-me/onevra) component library; ships as a single binary.

## Features (MVP, Windows first)

- **Clipboard history**: automatically captures text / HTML / images / file lists, preserving the raw multi-format data
- **Quick paste panel**: a global hotkey summons a frameless frosted-glass panel; type to search, Enter pastes back into the original app; the panel opens on the monitor of the active window (multi-monitor friendly)
- **Quick paste hotkeys**: `Ctrl+Alt+1`…`Ctrl+Alt+9` and `Ctrl+Alt+0` paste items 1–10 without opening the panel; the order matches the panel with no search (pinned first); each slot can be re-recorded or disabled in Settings. The panel shows the matching hotkey digit (1–9, 0) before each of the first ten items so you can see at a glance which key to press
- **Pinyin search**: `nihao` or `nh` finds “你好”, including common polyphonic words (重庆/银行, etc.)
- **Plain-text paste**: `Ctrl+Enter` pastes without formatting
- **Organization**: pin (`Ctrl+P`), delete (`Del`), automatic trimming at the capacity limit
- **Tags / groups**: `Ctrl+T` edits tags on the selected item; search `#tag` to filter, combinable with text/pinyin queries
- **Ignore rules**: case-insensitive substring rules in Settings; matching content is never recorded
- **Restore clipboard**: optionally put the previous clipboard content back after a paste (Settings toggle)
- **Privacy**: content marked confidential by password managers (Concealed) is never recorded
- **System integration**: tray icon, launch at login, single instance, auto-hide on focus loss (clicking anywhere else dismisses the panel)
- **Localization**: Simplified Chinese / English / follow system, switchable live in Settings; the UI, tray, dialogs, relative times and history previews (image/file summaries) are all localized, and switching applies to existing history too
- **Configurable hotkeys**: press a new combination in Settings to record it, with conflict detection and persistence; the main hotkey and the 10 quick-paste slots share one recorder
- **Image thumbnails**, localized relative times, usage counts

## Shortcuts

| Key | Action |
|---|---|
| `Alt+Shift+Space` | Show/hide the panel (default; re-recordable in Settings, falls back to an alternative if taken) |
| `Ctrl+Alt+1`…`Ctrl+Alt+9` | Paste items 1–9 without opening the panel (defaults; per-slot record/disable) |
| `Ctrl+Alt+0` | Paste item 10 without opening the panel (default; record/disable) |
| `↑` / `↓` | Select an item |
| `Enter` | Paste in original formats |
| `Ctrl+Enter` | Paste as plain text |
| `Ctrl+P` | Pin/unpin |
| `Ctrl+T` | Edit tags of the selected item |
| `Del` | Delete the item |
| `Esc` | Clear search / close the panel |

## Development

Requirements: Go 1.27.4+ (no C compiler, no WebView).

```sh
go tool mygo dev     # run in dev mode (hot reload)
go test ./...        # headless UI tests + core/storage tests
go tool mygo build   # package: build/windows-amd64/ (incl. NSIS installer)
go run ./tools/dbdump  # dev helper: inspect the history database
go run ./tools/logo    # regenerate brand logo PNGs (-tray for the tray variant)
```

Building the executable directly (on Windows `-H=windowsgui` is required, otherwise a console window appears at startup):

```sh
go build -ldflags "-H=windowsgui -s -w" -o build/openditto.exe .
```

To restart a running instance, quit it gracefully with `--quit` instead of killing the process: a hard kill cannot remove the tray icon in time and leaves a "ghost icon" in the tray overflow (it disappears only when the mouse passes over it). `--quit` runs the normal shutdown path and removes the icon cleanly:

```sh
./build/openditto.exe --quit   # ask the running instance to quit; returns immediately if none is running
```

Data file: `%APPDATA%/openDitto/openditto.db` (SQLite via MyGo's official cgo-free plugin; search uses LIKE + pinyin index columns, FTS5 full-text indexing is deferred until the history grows).

## Architecture

```
main.go                  # app shell: panel/tray/settings/paste/quick-paste slot orchestration (MyGo + Onevra)
internal/
├── core/                # framework-agnostic core: Clip model, hash dedup, history service, pinyin index
├── storage/             # SQLite implementation of core.Repository
├── watcher/             # Clipboard.OnChanged → multi-format normalization → insert
├── paste/               # simulate paste (Windows keybd_event syscall; macOS osascript; Linux xdotool/wtype)
├── foreground/          # monitor of the foreground window + forced foreground activation (GetForegroundWindow/MonitorFromWindow/AttachThreadInput)
├── i18n/                # language catalogs, system language detection, relative-time/preview localization
└── logo/                # pure-Go rasterizer of the brand mark (full-color + tray/template variants)
tools/dbdump/            # read-only database inspection tool
tools/logo/              # CLI to regenerate logo PNGs from internal/logo
```

The core layer does not import MyGo, so the UI framework is replaceable; platform capabilities (watching/hotkeys/tray/multi-format) come from MyGo. The hand-written platform pieces are key injection (`internal/paste`) and foreground monitor selection / forced activation (`internal/foreground`). Forced activation counters the Windows foreground lock: when a hotkey fires our process is not the foreground one, so a plain `SetForegroundWindow` can fail silently; if the panel never truly activates, "click elsewhere to hide" never triggers. `AttachThreadInput` borrows the foreground thread's input queue to guarantee activation.

## Roadmap

- [x] M1 Windows MVP: watch → store → search → paste main path
- [x] Quick paste: global hotkeys for items 1–10, per-slot customization/disable
- [x] Localization: Simplified Chinese / English / follow system, live switching
- [x] M2 polish: groups/tags, ignore rules, restore clipboard after paste
- [x] M3 cross-platform: macOS / Linux build + system-tool paste (osascript / xdotool / wtype); on-device verification pending
- [ ] M4 distribution: signing, auto-update, CI; longer-term encrypted cross-device sync

## Known limitations

- On Wayland, hotkeys/panel depend on compositor support (XDG portal / layer-shell)
- Simulated paste on macOS needs osascript + Accessibility permission; on Linux needs xdotool (X11) or wtype (Wayland). Without them the item is copied to the clipboard but not auto-pasted
- Search is LIKE substring matching (fine for hundreds of items); FTS5 full-text indexing is deferred until the history grows
- The pinyin index covers only the first 2000 characters of each item; polyphonic readings are capped at 16 combinations, beyond which the primary reading is used (go-pinyin, pure Go)
- History previews are stored as canonical Chinese templates and rendered in the current language at display time; the search index for image/file items is still based on the Chinese templates, so English keywords (e.g. `image`) do not match those items yet
