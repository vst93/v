# v — Gadgets under the terminal

**English** · [简体中文](README.zh-CN.md)

A single binary that bundles the small command-line tools you keep rewriting:
timestamp conversion, JSON viewing, diffing, encoding, clipboard helpers,
QR codes, translation, password generation — plus a launcher for Codex and an
AI commit-message generator. Written in Go, cross-platform, plugin-based.

```bash
v tt                        # 1765533341 -> 2025-12-12 15:15:41
v jv -file data.json        # editor-style JSON viewer
v qr "https://example.com"  # QR code right in the terminal
```

## Features

- **One binary, many gadgets** — every tool is a subcommand: `v <command>`
- **Cross-platform** — macOS, Linux, Windows, and Android/Termux
- **Pipeline-friendly** — reads stdin, writes stdout, plays well with `xargs`, `fzf`, etc.
- **Clipboard-aware** — `-clip` to read, `-copy` to write
- **Consistent flags** — the same flag means the same thing in every plugin
- **Plugin architecture** — new commands are a directory plus one registration line
- **Self-updating** — `v update` fetches the latest release and verifies its checksum

## Installation

### Homebrew (macOS)

```bash
brew install vst93/tap/v
```

### Install script (Linux / macOS / Termux)

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/vst93/v/refs/heads/main/cmd/install.sh)"
```

### Build from source

```bash
git clone https://github.com/vst93/v.git
cd v
make build          # or: go build -o v .
./v -h
./v -version        # "dev" for local builds, the release tag for published ones
```

### Update

`v update` checks the latest GitHub release, downloads the package for the
current platform, verifies its SHA256 checksum, and replaces the running binary.

```bash
v update
```

Official release installs on macOS, Linux, Windows, and Android/Termux are
supported. Homebrew-managed installations should use Homebrew so its package
links remain correct:

```bash
brew update && brew upgrade v
```

A local development build (`v -version` prints `dev`) cannot be updated in
place. Install a release with the official installer instead.

## Commands

Every command has its own page with examples, options, and key bindings.
`v <command> -h` prints the same help from the terminal.

### Coding & AI

| Command | Alias | What it does |
|---------|-------|--------------|
| [`lcwpm`](docs/en/lcwpm.md) | `lc` | Launch Codex CLI with any model configured in Pi — interactive picker, `list`, and `doctor` |
| [`gencm`](docs/en/gencm.md) | `gc` | Generate a Conventional Commits message from your git diff using an OpenAI-compatible model |

### Text & data

| Command | Alias | What it does |
|---------|-------|--------------|
| [`jv`](docs/en/jv.md) | — | Editor-style JSON viewer: folding, search, path filter, inline editing, format/minify/escape |
| [`json2excel`](docs/en/json2excel.md) | `j2e` | Convert JSON to Excel (`.xlsx`) with dot-path key drilling and nested-column expansion |
| [`diff`](docs/en/diff.md) | — | Side-by-side diff viewer with word-level highlighting; file, clipboard, pipe, or paste mode |
| [`codec`](docs/en/codec.md) | `cc` | Encode/decode Base64, Base32, URL, Hex, HTML, and Unicode — CLI or live TUI |
| [`tr`](docs/en/tr.md) | — | Chinese ↔ English translation via Youdao, Google Translate, and CNKI |
| [`cp`](docs/en/cp.md) | — | Copy text to the clipboard; pipe-friendly with optional trimming |

### Files, terminal & system

| Command | Alias | What it does |
|---------|-------|--------------|
| [`pwd`](docs/en/pwd.md) | — | Print the working directory and copy it to the clipboard |
| [`save2file`](docs/en/save2file.md) | `s2f` | Save clipboard/pipe/argument text to a timestamped file and reveal it |
| [`qr`](docs/en/qr.md) | `qrcode` | QR codes in the terminal, inline terminal images, PNG preview and export |
| [`awake`](docs/en/awake.md) | — | Keep the system awake, with a calm full-screen status display |
| [`shutdown`](docs/en/shutdown.md) | — | Schedule a shutdown or restart after a countdown, foreground or background |
| [`vc`](docs/en/vc.md) | — | Share text in real time between CLI and browser through a channel |

### Everyday utilities

| Command | Alias | What it does |
|---------|-------|--------------|
| [`tt`](docs/en/tt.md) | — | Convert between Unix timestamps and human-readable dates |
| [`genpwd`](docs/en/genpwd.md) | `gp` | Cryptographically secure password generator with an interactive TUI |
| [`calc`](docs/en/calc.md) | `calculator` | Expression calculator with functions, constants, and a TUI |

### Built-in

| Command | What it does |
|---------|--------------|
| `v update` | Update `v` to the latest release (see [Update](#update)) |
| `v -h` | List every command |
| `v -version` | Print the version |

## Shared conventions

These flags mean the same thing across plugins:

| Flag | Meaning |
|------|---------|
| `-pipe` | Read from pipe/stdin (auto-detected, you rarely type it) |
| `-file <path>` | Read input from a file |
| `-clip` | **Read** the clipboard as input |
| `-url <url>` | Read input from a URL |
| `-out <path>` | Write the result to a file |
| `-copy` | **Write** the result to the clipboard |
| `-tui` | Interactive TUI mode |
| `-raw` | Plain text output, no colors |
| `-h` | Show help |

Input priority: `-pipe` > `-file` > `-url` > positional argument > clipboard.

Two documented exceptions: `jv` keeps its short mode letters (`-f` `-c` `-e`
`-u` `-i`), and `diff` uses `-left`/`-right` because it takes two inputs.

- **Configuration** — plugins that need settings share `~/.v_tools/settings.ini`
  (`[gcm]`, `[lcwpm]`, `[tr]`, …).
- **Terminal theme** — interactive TUIs detect light/dark terminals automatically.
  See [Terminal theme](docs/en/terminal-theme.md) and the `V_THEME` override.
- **No plugin is required** — commands are independent; install once, use what you need.

## Development

### Project structure

```
v/
├── main.go                 # Entry point: settings, pipe detection, aliases, dispatch
├── Makefile                # build / test / release targets (owns version ldflags)
├── cmd/install.sh          # Installer for Linux/macOS/Termux
├── service/
│   ├── plugin.go           # Plugin registry and PluginTemplate interface
│   └── help.go             # Help() output; VVersion (injected at link time)
├── setting/ini.go          # ~/.v_tools/settings.ini
├── update/                 # `v update` implementation
├── plugin/
│   ├── internal/theme/     # Shared light/dark terminal theme engine
│   ├── lcwpm/              # Codex launcher with a Pi model picker
│   ├── gcm/                # AI commit message generator
│   ├── jv/                 # JSON viewer / formatter / TUI
│   ├── json2excel/         # JSON -> Excel converter
│   ├── diff/               # Side-by-side diff viewer
│   ├── codec/              # Encode/decode utility
│   ├── cp/                 # Clipboard copy
│   ├── tr/                 # Translation service
│   ├── pwd/                # Working directory + clipboard
│   ├── save/               # Save text to a file
│   ├── qr/                 # QR code generator
│   ├── awake/              # Keep-awake helper
│   ├── shutdown/           # Scheduled shutdown / restart
│   ├── tt/                 # Timestamp converter
│   ├── genpwd/             # Password generator
│   ├── calc/               # Expression calculator
│   ├── vc/                 # Multi-device text sharing
│   └── template/           # Copy-paste scaffold (not registered)
└── docs/
    ├── en/                 # Per-command documentation (English)
    └── zh/                 # Per-command documentation (Chinese)
```

### Adding a new plugin

1. Create a directory under `plugin/` (or copy `plugin/template/`).
2. Implement the `PluginTemplate` interface:

```go
type PluginTemplate interface {
    Init() error
    Run(args []string) error
    Stop() error
    GetName() string
    GetVersion() string
    GetDescription() string
    GetCommand() string
    GetAliases() []string
    GetArgs() map[string]string
    GetAuthor() string
}
```

3. Register it in `service/plugin.go` (`Plugin.List()`).
4. Follow the shared flag conventions — in particular, always handle `-h`.
5. Add `docs/en/<command>.md` and `docs/zh/<command>.md`, then link both from
   the command tables in `README.md` and `README.zh-CN.md`.

### Build and test

The version reported by `v -version` is injected at link time. It is `dev` for
local builds and the release tag for published binaries.

```bash
make build                    # dev build
make build VERSION=0.0.6      # inject a specific version
make test                     # go vet ./... && go test ./...
make release VERSION=0.0.6    # cross-compile all platforms into ./output
make help                     # list targets
```

Note the build target is `.`, not `main.go` — the root package spans several files.

```bash
go test ./...
go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
```

## License

GNU GPL v3 — see the [LICENSE](LICENSE) file for details.

## Author

Created by [vst93](https://github.com/vst93).
