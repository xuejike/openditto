<div align="center">

<img src="resources/logo.png" alt="openDitto logo" width="120">

# openDitto

**A fast, private, cross-platform clipboard manager — Ditto, reborn in pure Go.**

[![Release](https://img.shields.io/github/v/release/xuejike/openditto)](https://github.com/xuejike/openditto/releases)
[![CI](https://github.com/xuejike/openditto/actions/workflows/ci.yml/badge.svg)](https://github.com/xuejike/openditto/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/xuejike/openditto)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/xuejike/openditto)](go.mod)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-blue)](#install)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](#contributing)

English | [简体中文](README.zh-CN.md)

</div>

---

openDitto remembers everything you copy — text, rich text, images and file lists — and lets you bring any
item back with a keystroke. A global hotkey summons a frameless frosted-glass panel on the monitor you are
working on; type to search (pinyin included), press Enter, and the item is pasted back into the app you came
from. Your history never leaves your machine.

Built on the [MyGo](https://github.com/egoist/mygo) native UI framework (GPU-rendered, no WebView) and the
[Onevra](https://github.com/oneo-me/onevra) component library. **Pure Go, zero cgo, single binary.**

## Features

- **Full-fidelity history** — captures text / HTML / PNG / file lists and keeps the raw multi-format data, so pasting restores exactly what you copied.
- **Summon & paste** — global hotkey opens the panel on the active window's monitor (multi-monitor and mixed-DPI friendly); Enter pastes, `Ctrl+Enter` pastes plain text; `Shift+↑/↓` multi-selects items and Enter pastes their texts merged; clicking anywhere else dismisses it.
- **Quick paste** — `Ctrl+Alt+1`…`9` / `0` paste items 1–10 without opening the panel; every slot is re-recordable or disableable, and the panel shows the matching digit badge.
- **Search that understands Chinese** — substring, full pinyin (`nihao`) and initials (`nh`), plus `#tag` filters combinable with text queries.
- **Organize** — pin (`Ctrl+P`), tag (`Ctrl+T`), delete (`Del`), capacity-based auto trimming.
- **Ignore rules** — case-insensitive substring rules; matching content (e.g. passwords, verification codes) is never recorded.
- **Restore clipboard** — optionally put the previous clipboard content back after a paste.
- **Private by design** — local SQLite only; content marked confidential by password managers (Concealed) is never read.
- **System integration** — tray icon, launch at login, single instance, graceful `--quit`.
- **Localized** — Simplified Chinese / English / follow system, switchable live; UI, tray, dialogs, relative times and history previews all follow.
- **Update check** — checks GitHub Releases at startup (toggleable) or on demand from tray/Settings; offers to open the download page, never silently replaces the running binary.

## Install

Download the latest build from [**Releases**](https://github.com/xuejike/openditto/releases):

| Asset | For |
|---|---|
| `openditto-setup-<ver>-amd64.exe` | Windows installer (NSIS, per-user, optional launch at login) |
| `openDitto-<ver>-windows-amd64-portable.zip` | Windows portable — unzip and run `openditto.exe` |
| `openditto-<ver>.dmg` | macOS universal (Apple silicon + Intel) — drag openDitto to Applications |
| `openditto_<ver>_amd64.deb` / `_arm64.deb` | Debian / Ubuntu — `sudo apt install ./openditto_<ver>_amd64.deb` |
| `openditto-<ver>-1.x86_64.rpm` / `.aarch64.rpm` | Fedora / openSUSE — `sudo dnf install ./openditto-<ver>-1.x86_64.rpm` |
| `openditto-<ver>-linux-amd64.tar.gz` / `-arm64.tar.gz` + `install.sh` | Any distro, no root — put both in one folder and run `sh install.sh` (installs to `~/.local`) |

> Windows binaries are currently unsigned, so SmartScreen may warn on first run; choose "More info → Run anyway".
> openDitto uses [SignPath Foundation](https://signpath.org) for code signing of its Windows releases (free code signing for open source).
> Enrollment is in progress; until the first signed release, downloads are unsigned and SmartScreen may warn on first run — choose "More info → Run anyway".
> Details: [docs/code-signing.md](docs/code-signing.md).
> The macOS app is ad hoc signed and not notarized, so Gatekeeper blocks the first launch; right-click openDitto in Applications → Open, then confirm.
> Auto-paste needs Accessibility permission (System Settings → Privacy & Security → Accessibility).

> On Linux, auto-paste needs `xdotool` (X11) or `wtype` (Wayland); without them items are copied but not pasted.

Or build from source — see [Development](#development).

## Usage

1. Launch openDitto; it lives in the system tray.
2. Copy anything as usual.
3. Press `Alt+Shift+Space` (default) to open the panel, type to filter, `Enter` to paste.
4. Or press `Ctrl+Alt+1`…`0` to paste one of the ten most recent items directly.

### Shortcuts

| Key | Action |
|---|---|
| `Alt+Shift+Space` | Show/hide the panel (default; re-recordable in Settings) |
| `Ctrl+Alt+1`…`Ctrl+Alt+9` | Paste items 1–9 without opening the panel |
| `Ctrl+Alt+0` | Paste item 10 without opening the panel |
| `↑` / `↓` | Select an item (leaves multi-select) |
| `Shift+↑` / `Shift+↓` | Extend the selection across multiple items |
| `Enter` | Paste in original formats; with multiple items selected, paste their texts merged |
| `Ctrl+Enter` | Paste as plain text |
| `Ctrl+P` | Pin/unpin |
| `Ctrl+T` | Edit tags of the selected item |
| `Del` | Delete the item |
| `Esc` | Exit multi-select / clear search / close the panel |

All hotkeys (main + 10 quick slots) are re-recordable in **Settings → Shortcuts**, with conflict detection.

### Settings

Settings is organized in three tabs:

- **General** — language, history capacity, launch at login, restore clipboard after paste, update check at startup, clear history.
- **Shortcuts** — main hotkey and the ten quick-paste slots (record / disable per slot).
- **Ignore rules** — substring rules with inline help and examples; matching content is never recorded.

### Data & privacy

History lives in a local SQLite file: `%APPDATA%/openDitto/openditto.db` (Windows). Nothing is uploaded,
telemetry-free. Confidential clipboard content (password-manager "Concealed" marker) is skipped without reading.

## Development

Requirements: **Go 1.27.4+**. No C compiler, no WebView, no cgo.

```sh
go tool mygo dev       # run in dev mode (hot reload)
go test ./...          # headless UI tests + core/storage tests
go tool mygo build     # package: build/windows-amd64/ (incl. NSIS installer)
go tool mygo build -platform darwin/universal  # on macOS: build/darwin-universal/ (.app + .dmg)
go run ./tools/dbdump  # dev helper: inspect the history database
go run ./tools/logo    # regenerate brand logo PNGs (-tray for the tray variant)
```

Plain executable build (on Windows `-H=windowsgui` is required, otherwise a console window appears):

```sh
go build -ldflags "-H=windowsgui -s -w" -o build/openditto.exe .
```

Restart a running instance gracefully with `--quit` (a hard kill leaves a ghost tray icon):

```sh
./build/openditto.exe --quit
```

### Architecture

```
main.go                  # app shell: panel/tray/settings/paste/quick-slot orchestration (MyGo + Onevra)
internal/
├── core/                # framework-agnostic core: Clip model, hash dedup, history service, pinyin index, tags/ignore
├── storage/             # SQLite implementation of core.Repository (cgo-free plugin)
├── watcher/             # Clipboard.OnChanged → multi-format normalization → insert
├── paste/               # simulate paste (Windows keybd_event; macOS osascript; Linux xdotool/wtype)
├── foreground/          # foreground-window monitor selection + forced activation (Windows foreground lock)
├── i18n/                # language catalogs, system language detection, relative-time/preview localization
└── logo/                # pure-Go rasterizer of the brand mark (full-color + tray/template variants)
tools/dbdump/            # read-only database inspection tool
tools/logo/              # CLI to regenerate logo PNGs from internal/logo
```

The core layer does not import MyGo, so the UI framework is replaceable. Platform capabilities (watching,
hotkeys, tray, multi-format clipboard) come from MyGo; the hand-written platform pieces are key injection
(`internal/paste`) and foreground selection/activation (`internal/foreground`).

## Roadmap

- [x] M1 Windows MVP: watch → store → search → paste
- [x] Quick paste hotkeys (1–10, per-slot customization)
- [x] Localization (zh-CN / en / follow system, live switching)
- [x] M2 polish: tags/groups, ignore rules, restore clipboard after paste
- [x] M3 cross-platform: macOS / Linux build + system-tool paste (on-device verification pending)
- [x] M4a distribution: GitHub Actions CI (test + cross-compile) and tag-triggered release packaging; in-app update check against GitHub Releases
- [ ] M4b code signing via SignPath Foundation (free OSS signing; CI integration ready, application pending — see [docs/code-signing.md](docs/code-signing.md)) + silent auto-update install; longer-term encrypted cross-device sync

## Known limitations

- Wayland hotkeys/panel depend on compositor support (XDG portal / layer-shell).
- macOS paste needs osascript + Accessibility permission; Linux needs xdotool (X11) or wtype (Wayland). Without them the item is copied but not auto-pasted.
- Search is LIKE substring matching (fine for hundreds of items); FTS5 deferred until history grows.
- Pinyin index covers the first 2000 characters per item; polyphonic readings capped at 16 combinations.
- Image/file previews are stored as canonical Chinese templates and localized at display time; their search index is still Chinese-based.

## Contributing

Issues and pull requests are welcome. Please:

1. Open an issue first for non-trivial changes so we can agree on scope.
2. Keep the zero-cgo / pure-Go constraint; `internal/core` must stay framework-agnostic.
3. Add or update tests (`go test ./...` must pass); UI changes are covered by headless `ui.Tester` tests.
4. Write commit messages and code comments in Chinese (project convention); user-facing strings go through `internal/i18n` (zh + en).
5. Run `gofmt` on touched files.

## License

[MIT](LICENSE) © xuejike and openDitto contributors.

## Acknowledgments

- [Ditto](https://ditto-cp.sourceforge.io/) — the classic Windows clipboard manager that inspired this project.
- [MyGo](https://github.com/egoist/mygo) — pure-Go native UI framework.
- [Onevra](https://github.com/oneo-me/onevra) — component library.
- [go-pinyin](https://github.com/mozillazg/go-pinyin) — pinyin indexing.