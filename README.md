# v - Gadgets under the terminal

A collection of useful command-line tools for developers. Built with Go, designed for productivity.

## Features

- **Cross-platform**: Works on macOS, Linux, Windows, and Android
- **Plugin architecture**: Easy to extend with new commands
- **Pipeline support**: Works with stdin/stdout for seamless integration
- **Clipboard integration**: Copy results with a single command

## Installation

### Homebrew (macOS)
```bash
# install
brew install vst93/tap/v

# uninstall
brew uninstall v
```

### Shell Script (Linux/macOS)
```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/vst93/v/refs/heads/main/cmd/install.sh)"
```

### Manual Build
```bash
git clone https://github.com/vst93/v.git
cd v
make build          # or: go build -o v .
./v -h
./v -version        # "dev" for local builds, the release tag for published ones
```

### Update

`v update` checks the latest GitHub release, downloads the package for the current
platform, verifies its SHA256 checksum, and replaces the running binary.

```bash
v update
```

The command supports official release installs on macOS, Linux, Windows, and
Android/Termux. Homebrew-managed installations should use Homebrew so its
package links remain correct:

```bash
brew update && brew upgrade v
```

A local development build (`v -version` prints `dev`) cannot be updated in
place. Install a release with the official installer instead.

## Flag Conventions

The same flag means the same thing in every plugin:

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

## Available Commands

### lcwpm - Launch Codex with a Pi model

`lcwpm` and its alias `lc` read Pi's model configuration on each invocation.
The inline picker searches by provider, name, or model ID. Use the arrow keys
and Enter to select a model, then choose a thinking level and press Enter to
launch. Esc goes back from the thinking menu and closes the model picker.
Ctrl+C exits either screen. Ctrl+P probes a selected Completions endpoint
after confirmation. The probe sends a small Responses request that may incur
charges.

```bash
v lc
v lc list
v lc doctor
v lc --config "~/Pi profiles/models.json" list
v lc provider/model -- resume --last
v lc provider/model -- exec "Summarize this repository"
```

Configuration lookup checks `--config`, then `PI_CODING_AGENT_DIR/models.json`,
then `~/.pi/agent/models.json`. Static credentials come from the adjacent
`auth.json`, the provider's configured key, or its official environment
variables. The embedded Pi 1.8.0 catalog supplies metadata for explicitly
configured providers. `list` and `doctor` run offline.

`list` groups models by launch status instead of repeating the status on every
row. Each group shows the first five models and points at `-all` for the rest:

```text
$ v lc list
Responses — launches directly (61)
  agentrouter/gpt-6-astra        GPT-6 Astra
  magpie-lan/auto-gpt-6-2-astra  Auto GPT-6.2 Astra
  … 56 more · v lc list -all

Completions — Ctrl+P probes Responses first (426)
  deepseek/deepseek-flash         DeepSeek V4.1 Flash
  … 421 more · v lc list -all

Not launchable — disabled — protocol unsupported by Codex (47)
  opencode/claude-fable-5  Claude Fable 5
  … 42 more · v lc list -all
```

`doctor` adds the part the picker cannot show: which fields come from your
`models.json` and which are filled in from Pi's catalog. `E` is explicit, `I`
is inherited from the provider block, `B` is built-in catalog metadata, and `·`
is a default or an unresolved field. Models that resolve the same way share one
record, so the section stays short even with hundreds of models:

```text
$ v lc doctor
Pi models "~/.pi/agent/models.json" (default, catalog 1.8.0)
Pi credentials "~/.pi/agent/auth.json"
Native Codex "/usr/lib/openai-codex/bin/codex"
Codex version 0.174.0
Responses — launches directly (1)
  example/gpt-responses  GPT Responses

Completions — Ctrl+P probes Responses first (1)
  example/qwen-local  Qwen Local

E explicit · I inherited · B built-in · · default or unresolved
1 of 2 models declare their own fields; the rest use built-in Pi metadata.
1 models need no detail; the grouped list above is their whole record.

example/gpt-responses  compatible (static)
  api=E baseUrl=E name=E reasoning=E contextWindow=E maxTokens=E
  credential models.json
  Codex controls the output token limit
```

Both modes size their columns to the terminal, fall back to 80 columns when
output is piped, and truncate long names with `…` instead of wrapping.

The picker uses the shared `~/.v_tools/settings.ini` file under `[lcwpm]`.
`Ctrl+L` switches English and Chinese. It remembers the last launched
`provider/model` there and highlights it on the next launch. `--lang en`
and `--lang zh` set the saved language without opening the picker. The saved
language alone decides the output language of `list`, `doctor` and the picker;
`LANG` and `LC_ALL` are ignored, and no saved value means English.

Responses protocol, endpoint, credentials and required model fields determine
launch eligibility. Pi reasoning metadata and differences in sampling and
request behavior appear in `doctor` as warnings. Codex uses its configured
reasoning effort by default. The picker offers the levels that map from
Pi's Responses defaults or `thinkingLevelMap` to a Codex effort. Known
models also use the bundled Codex model catalog to filter the choices.
For a direct launch, use `v lc --thinking high provider/model`. When the
level has no compatible mapping, Codex uses its configured effort.

Launch support requires native Codex CLI 0.174.0 on Linux or macOS. The
launcher replaces its process with Codex at the same PID and uses Codex's
embedded server. The session runs in the existing directory with the user's
Codex home, permissions and session history. Credential values enter Codex
through per-process environment variables. See `v lc doctor` for model
compatibility and the Codex executable path.

Codex sub-agents start from the parent thread's effective model and
model-provider configuration. This means a sub-agent inherits the provider
selected by `lc`, including the injected URL, protocol and request headers.
Codex's `agents.default_subagent_model`, an explicit `spawn_agent` model,
or an agent role can select another model. The provider context remains the
parent provider, so the selected model must be accepted by that endpoint.

### pwd - Print Working Directory

Print the current directory path and automatically copy it to clipboard.

```bash
$ v pwd
📁 Current Directory:
/Users/vst/Code/goProgram/v
✅ Copied to clipboard
```

### save2file - Save Text to File

Write text to a new text file. Input defaults to the clipboard and falls back
through pipe and positional arguments; output defaults to `~/Downloads` with a
second-level timestamp filename. After saving, the file manager reveals the
file when the platform supports it. `s2f` is the short form.

```bash
# Save the clipboard text to ~/Downloads/<timestamp>.txt
$ v save2file

# Save piped text
$ echo "hello" | v save2file

# Save text passed as an argument
$ v save2file "hello world"

# Custom filename and directory
$ v save2file -name notes.txt -dir ~/notes

# Full custom path
$ v save2file -out /tmp/note.txt
```

Reveal behavior: `open -R` on macOS, Explorer's select on Windows, and
FileManager1 (`dbus`) or `xdg-open` on Linux. Use `-no-reveal` to skip it.

### awake - Prevent System Sleep

Keep the computer awake with a calm full-screen live status display. Press `q`, `Esc`, or
`Ctrl-C` to exit, or provide `-d` for an automatic timeout.

```bash
# Keep awake until interrupted
$ v awake

# Keep awake for 30 minutes
$ v awake -d 30m
```

The plugin uses the native mechanism on each platform: `caffeinate` on macOS,
`systemd-inhibit` on Linux, and `SetThreadExecutionState` on Windows.

### tt - Timestamp Converter

Provides mutual conversion between timestamps and human-readable dates.

```bash
# Current Unix timestamp (seconds)
$ v tt
1641038400

# Current Unix timestamp (milliseconds)
$ v tt -m
1765533341652

# Convert date string to timestamp
$ v tt '2022-01-01 12:00:00'
1641038400

# Convert timestamp to date string
$ v tt 1641038400
2022-01-01 20:00:00
```

### json2excel - JSON to Excel Converter

Convert JSON data to Excel (.xlsx) files with support for nested objects and key drilling.

```bash
# Convert JSON file to Excel
$ v json2excel -file 'data/input.json' -k 'data.list'

# Convert JSON string directly
$ v json2excel '[{"name":"张三","age":25},{"name":"李四","age":30}]'

# Use pipe input
$ curl -s 'https://api.example.com/data' | v json2excel -k 'items'

# Specify output path
$ v json2excel -file 'data.json' -out '/custom/path/output.xlsx'

# Keep nested JSON as strings (don't expand columns)
$ v json2excel -file 'data.json' -unexpand
```

**json2excel options:**

| Option | Description |
|--------|-------------|
| `-file <path>` | Input JSON file path |
| `-out <path>` | Output file path (defaults to ~/Downloads) |
| `-k` | Drill down key, use dot separator (e.g., `-k data.list.items`) |
| `-unexpand` | Don't expand nested JSON objects to multiple columns |
| `-pipe` | Read JSON from stdin/pipe (auto-detected) |
| `-h` | Show help |

Inline JSON is passed as a positional argument. Input priority: pipe > `-file` > argument.

### tr - Text Translator

Translate between Chinese and English using Youdao, Google Translate and CNKI (requires
internet). Text containing Chinese defaults to English; other text defaults to
Chinese. Use `-to en` or `-to zh` to choose the translation target for mixed-language
text. Youdao first looks up Chinese-English or English-Chinese entries, including
phrases, definitions and pronunciation. If a phrase is not in its dictionary,
Youdao's separate translation endpoint translates it to the selected language.

```bash
# English → Chinese
$ v tr 'Hello World'

# Chinese → English
$ v tr '你好世界'

# Choose the target language
$ v tr -to zh 'Go is fast，适合 CLI'

# Translate piped text; print only the translation
$ echo '你好世界' | v tr -raw
Hello World

# Read the clipboard and copy the translation back
$ v tr -clip -copy

# Enable/disable translation engines (saved in ~/.v_tools/settings.ini)
$ v tr -enable-google
$ v tr -disable-google
$ v tr -enable-cnki
$ v tr -disable-cnki
```

| Option | Description |
|--------|-------------|
| `-to en\|zh` | Target for Google, CNKI and Youdao translation; dictionary lookup auto-detects |
| `-clip` | Read input from the clipboard |
| `-raw` | Print only the first successful result to arrive, without colors |
| `-copy` | Copy the first successful translation to the clipboard |
| `-h` | Show help (also `-help` / `--help`) |

Input priority: pipe > positional text > `-clip`. Youdao starts first, with CNKI
and Google running concurrently. Terminal output always displays **Youdao → CNKI →
Google**: each enabled engine has its own loading animation, replaced in place as
soon as its result arrives. The colored headings, numbered definitions and brief
errors remain. Redirected output prints the complete results once in that order,
without loading animations. Long results are shown in full when loading finishes.
`-raw` and `-copy` use the first successful result to arrive, including Youdao
translations or definitions. A failed engine does not discard another engine's
successful result. Youdao automatically falls back to translation when its
dictionary has no entry, keeping the same loading indicator and result position.
Request failures use short messages without network details.

### genpwd - Random Password Generator

Generate cryptographically secure random passwords with an interactive TUI for configuring rules.

**Short command:** `gp` (alias for `genpwd`)

```bash
# Interactive TUI (default) - configure rules and generate passwords
$ v gp

# Generate a 20-char password to stdout
$ v gp -l 20

# Generate 5 passwords of length 12
$ v gp -l 12 -n 5

# Generate and copy to clipboard
$ v gp -l 16 -copy

# No special characters
$ v gp -l 16 -ns
```

**Interactive TUI keys:**

| Key | Action |
|-----|--------|
| `←` `→` | Adjust length (presets: 8 12 16 20 24 32 48 64) |
| `Enter` | Custom length input (on length row) |
| `Space` | Next preset / toggle checkbox |
| `Tab` / `↑↓` | Navigate between options |
| `r` | Regenerate password |
| `y` | Copy password to clipboard |
| `q` | Quit |

**Options:**

| Option | Description |
|--------|-------------|
| `-l N` | Password length (default 16) |
| `-n N` | Number of passwords (non-interactive, default 1) |
| `-nl` | Exclude lowercase letters |
| `-nu` | Exclude uppercase letters |
| `-nd` | Exclude digits |
| `-ns` | Exclude special characters |
| `-copy` | Copy to clipboard (non-interactive) |
| `-tui` | Force interactive TUI mode |
| `-h` | Show help |

### jv - JSON Viewer

Editor-style JSON viewer (utools-like): line numbers, syntax highlighting, code folding,
search panel, path filter bar, smooth mouse/touchpad scrolling, and text editing with
graceful fallback for invalid JSON.

```bash
# Interactive viewer (from clipboard)
$ v jv

# Format (pretty-print) JSON
$ v jv -f

# Compress (minify) JSON
$ v jv -c

# Inline JSON/text as a positional argument
$ v jv -f '{"name":"jv"}'

# Read from file
$ v jv -file data.json

# Read from URL
$ v jv -url https://api.example.com/data

# Format a file and copy the result
$ v jv -f -file data.json -copy

# Format a file and write the result somewhere else
$ v jv -f -file data.json -out pretty.json

# Pipe input
$ cat data.json | v jv
```

**Modes:** `-f` format · `-c` compress · `-e` escape to `\uXXXX` · `-u` unescape ·
`-tui` (or `-i`) interactive viewer, which is the default.

**Options:** `-sort` sort keys · `-raw` no colors · `-file <path>` · `-url <url>` ·
`-clip` · `-out <path>` · `-copy` · `-h`.

`jv` keeps its short mode letters for historical reasons — note that here `-c`
means *compress*, not *copy*. Use `-copy` to copy. Writing to `-out` or `-copy`
always produces plain text, never ANSI colors.

The interactive viewer adapts to light and dark terminal themes: it queries
the terminal directly (OSC 11; supported by VS Code, iTerm2, Alacritty, kitty,
WezTerm, …) and falls back to `COLORFGBG`. It picks matching cursor-line,
selection, panel and help-box colors. If detection fails on your terminal,
force a theme with `V_THEME=light` or `V_THEME=dark`.

Input priority: pipe > `-file` > `-url` > positional argument > clipboard.

### Terminal theme (all TUI plugins)

The interactive TUIs (`jv`, `codec`, `diff`, `genpwd`) share a theme engine
(`internal/theme`): they detect a light vs dark terminal — OSC 11 query first
(VS Code, iTerm2, Alacritty, kitty, WezTerm, …), `COLORFGBG` as fallback,
`V_THEME=light|dark` as a manual override — and pick matching accent,
panel, selection and status colors. New plugin TUIs should call
`theme.Init(true)` + `theme.ApplyTView()` at startup and take colors from
`theme.Current()` instead of hardcoding them.

Non-JSON input opens as plain editable text without formatting. Editing the text back
into valid JSON automatically re-enables folding, path lookup and minified copy.

Viewer keys & mouse:

| Key / Mouse | Action |
|-------------|--------|
| `↑↓` / `j` `k` | Move cursor (`PgUp`/`PgDn` page, `g`/`G` first/last) |
| `Enter` / `Space` / `o` | Fold / unfold at cursor |
| `h` / `l` | Fold, jump to parent / unfold |
| `e` / `c` | Expand / collapse all |
| `i` | Inline edit (`Esc` done, `Ctrl-Z`/`Ctrl-Y` undo/redo) |
| `I` | Edit in `$EDITOR` (vim/vi/nano/notepad); returns on save |
| edit: `Shift`+arrows | Select text (`Ctrl-A` select all, `Ctrl-C`/`X`/`V` copy/cut/paste) |
| edit: `Ctrl`+`←`/`→` | Move by word |
| `f` | Reformat document |
| `/` or `Ctrl-F` | Search panel (`Enter` next, `Shift-Enter` prev, `Alt-C` case, `Alt-W` word, `Alt-R` regex) |
| `n` / `N` / `F3` | Next / previous match |
| `Tab` | Filter bar: `.key` `[0]` `["k"]` `.length` `.map(.k)` |
| `u` | Toggle `\uXXXX` display |
| `F` / `M` / `E` | Copy formatted / minified / minified+`\uXXXX` escaped JSON |
| `y` / `p` | Copy value / path at cursor |
| wheel | Scroll view (touchpad-smooth; cursor stays put) |
| click | Select line; double-click selects word & edits; click gutter chevron folds; drag to select text; drag scrollbar |
| `?` / `q` | Help / quit |

### diff - Side-by-side Diff Viewer

Interactive text comparison tool with word-level inline diff highlighting.
Supports file comparison, clipboard comparison, pipe input, and a paste mode
for quick ad-hoc diffs.

```bash
# Compare two files (interactive TUI)
$ v diff -left file1.txt -right file2.txt

# Compare file vs clipboard
$ v diff -left file.txt -clip

# Compare pipe input vs file
$ echo 'hello' | v diff -right file.txt

# Paste mode: paste left/right text directly in the TUI
$ v diff

# Inline unified diff output (no TUI)
$ v diff -left a.txt -right b.txt -inline
```

**Options:**

| Option | Description |
|--------|-------------|
| `-left <path>` | Left file path |
| `-right <path>` | Right file path |
| `-clip` | Read clipboard as a source |
| `-pipe` | Read from stdin/pipe (auto-detected, used as left side) |
| `-inline` | Output unified diff to stdout (no TUI) |
| `-raw` | Plain text output (with `-inline`, no colors) |
| `-h` | Show help |

**Diff viewer keys:**

| Key | Action |
|-----|--------|
| `↑↓` / `j` `k` | Navigate up/down |
| `n` / `N` | Next / previous diff hunk |
| `/` | Search (type term, Enter to jump) |
| `c` | Show only changed lines |
| `a` | Show all lines |
| `e` | Edit (return to paste mode) |
| `q` | Quit |

**Paste mode keys:**

| Key | Action |
|-----|--------|
| `Tab` | Switch left/right panel |
| `Ctrl-A` | Select all |
| `Ctrl-C` / `X` / `V` | Copy / cut / paste |
| `Ctrl-Z` / `Y` | Undo / redo |
| `Shift`+arrows | Select text |
| `Ctrl`+`←`/`->` | Move by word |
| `Ctrl-D` | Compute diff |
| `Esc` | Quit |

### cp - Copy to Clipboard

Copy text to clipboard. Designed for pipe mode to chain with other commands.

```bash
# Copy piped stdin to clipboard
$ echo "Hello World" | v cp

# Copy argument directly
$ v cp "some text"

# Trim whitespace before copying
$ printf '  \n  Hello  \n  ' | v cp -trim
# copies "Hello"

# Trim one side only
$ echo "  hello  " | v cp -triml   # copies "hello  "
$ echo "  hello  " | v cp -trimr   # copies "  hello"
```

**Options:**

| Option | Description |
|--------|-------------|
| `-trim` | Trim leading & trailing whitespace (spaces, tabs, newlines) |
| `-triml` | Trim leading whitespace only |
| `-trimr` | Trim trailing whitespace only |
| `-pipe` | Read from pipe/stdin (auto-detected) |
| `-h` | Show help |

Input priority: pipe > argument > clipboard.

### codec - Encode/Decode Utility

Encode and decode text using Base64, Base32, URL, Hex, HTML, or Unicode encoding.

**Short command:** `cc`

```bash
# Interactive TUI (no arguments)
$ v codec

# Base64 encode
$ v codec -b64 "Hello World"
SGVsbG8gV29ybGQ=

# Base64 decode
$ v cc -b64d "SGVsbG8gV29ybGQ="
Hello World

# URL encode
$ v codec -url "hello world&foo=bar"
hello+world%26foo%3Dbar

# Hex encode
$ v codec -hex "Hello"
48656c6c6f

# HTML escape
$ v codec -html '<a href="x">test</a>'
&lt;a href=&#34;x&#34;&gt;test&lt;/a&gt;

# Unicode escape (supports emoji via surrogate pairs)
$ v codec -uni "你好"
\u4f60\u597d

# Pipe input
$ echo "Hello" | v codec -b64
SGVsbG8K

# Copy result to clipboard / write it to a file
$ v codec -b64 "secret" -copy
$ v codec -b64 "secret" -out secret.txt
```

**Modes:**

| Option | Description | Option | Description |
|--------|-------------|--------|-------------|
| `-b64` | Base64 encode | `-b64d` | Base64 decode |
| `-b32` | Base32 encode | `-b32d` | Base32 decode |
| `-url` | URL encode (percent-encoding) | `-urld` | URL decode |
| `-hex` | Hex encode | `-hexd` | Hex decode |
| `-html` | HTML escape | `-htmld` | HTML unescape |
| `-uni` | Unicode escape (non-ASCII to `\uXXXX`) | `-unid` | Unicode unescape |

**Options:**

| Option | Description |
|--------|-------------|
| `-file <path>` | Read from file path |
| `-clip` | Read from clipboard |
| `-pipe` | Read from pipe/stdin (auto-detected) |
| `-out <path>` | Write the result to a file |
| `-copy` | Copy result to clipboard |
| `-tui` | Interactive TUI (also the default with no mode) |
| `-h` | Show help |

Input priority: pipe > file > argument > clipboard.

**Interactive TUI** (`v codec` with no arguments) — fully mouse and touch driven:

| Key / Mouse | Action |
|-------------|--------|
| click / tap | Select a codec or mode, place the cursor, press a button |
| drag | Select text in the input area |
| wheel | Scroll input or output |
| `Tab` / `Shift+Tab` | Cycle focus: Input → Codec → Mode → Output → buttons |
| `↑` `↓` | Change selection (when a list is focused) |
| `1`-`6` | Quick-select codec (when the Codec list is focused) |
| `e` / `d` | Encode / decode (when the Mode list is focused) |
| `Ctrl-C` / `Ctrl-X` / `Ctrl-V` | Copy / cut / paste in the input area (system clipboard) |
| `Ctrl-Z` / `Ctrl-Y` | Undo / redo in the input area |
| `y` / `Ctrl-Y` | Copy the output to clipboard |
| `Ctrl-R` | Swap: feed the output back in and flip encode↔decode |
| `Ctrl-L` | Clear the input |
| `Esc` | Quit |

Conversion is live — the output updates as you type. Decode errors appear in the
output box instead of clearing it silently. Below 64 columns the Codec/Mode
column moves above the editor so nothing gets clipped.

### qr - QR Code Generator

Generate a QR code from text or a URL. By default, print a compact QR code in
the terminal. Use `-terminal` to display an image inside the terminal,
`-image` to preview a PNG with the system image viewer, or
`-save` to save it to the system Downloads directory. `qrcode` is an alias.

```bash
# Print a QR code in the terminal
$ v qr "https://example.com"

# Encode pipe input without adding a trailing newline
$ printf '%s' '你好，世界' | v qr

# Open a PNG in the default image viewer
$ v qr "hello" -image

# Display an image inside the terminal
$ v qr "hello" -terminal

# Display inside the terminal and also save to Downloads
$ v qr "hello" -terminal -save

# Save a PNG to Downloads (unique qr_<date>_<time>_<suffix>.png filename)
$ v qr "hello" -save

# Save and preview a 512×512 PNG
$ v qr "hello" -save -image -size 512

# Encode a text file and write a PNG to a custom path
$ v qr -file text.txt -out ./qr.png

# Encode clipboard text
$ v qr -clip
```

| Option | Description |
|--------|-------------|
| `-terminal` | Display an image inside a supported terminal; fall back to a text QR |
| `-protocol <name>` | `auto` (default), `iterm2`, `kitty`, or `text`; implies `-terminal` |
| `-image` | Preview a PNG using the system image viewer |
| `-save` | Save a PNG to the system Downloads directory |
| `-out <path>` | Save a PNG to this path; overrides the destination of `-save` |
| `-size <px>` | PNG width and height (default 256, maximum 4096; must fit the QR code) |
| `-file <path>` | Read text from a file (`~` supported) |
| `-clip` | Read clipboard text (also the default without input) |
| `-pipe` | Read pipe/stdin text (auto-detected) |
| `-raw` | Print the terminal QR without ANSI colors |
| `-h`, `-help`, `--help` | Show help |

Input priority: pipe > file > positional text > clipboard. Text is encoded
verbatim, including whitespace and newlines. Pass URLs as text to encode the
URL itself. All images are PNGs with a white quiet zone and medium error
correction. `-size` only affects PNG output.

Terminal images use the iTerm2 protocol in iTerm2, WezTerm, and VS Code, and the
Kitty protocol in Kitty and Ghostty. In VS Code, enable
`"terminal.integrated.enableImages": true` in settings. Detection uses terminal
environment variables; if image support is disabled in a recognized terminal,
enable it or use `-protocol text`. Other compatible terminals can explicitly
select `-protocol iterm2` or `-protocol kitty`. Apple Terminal and unrecognized
terminals fall back to the character QR. `-raw` and redirected stdout always
use text instead of image control sequences.

`-terminal` sends the image directly without creating a file. `-size` sets its
pixel dimensions (default 256); add `-save` or `-out` to keep a PNG as well.
tmux and GNU Screen use text in auto mode. For tmux image passthrough, enable
`set -g allow-passthrough on` and explicitly choose the outer terminal's protocol.

Preview alone creates a temporary PNG that remains in the system temp directory
so the viewer can read it after the command exits. Combine `-image` with `-save`
or `-out` to preview the saved file. Preview requires a desktop image viewer
(`open` on macOS, `rundll32` on Windows, `xdg-open` on Linux, or `termux-open`
on Android). Saving works without a desktop. The Downloads destination defaults
to `~/Downloads`, respects Linux's XDG download directory, and uses Termux's
`~/storage/downloads` when available on Android.

### vc - v-connection

Multi-device text sharing via a channel. Create a channel, share the
link/QR code/short code, and exchange text in real time between CLI and
browser.

```bash
# Create a new channel (default) - shows link, QR code, and short code
$ v vc

# Create with auto-copy: received text is copied to clipboard
$ v vc -copy

# Join a channel with a 4-char short code
$ v vc -join ab12

# Join (prompted for code)
$ v vc -join

# Use a custom server
$ v vc -host https://my-server.com

# Pipe mode: send text without interactive session
$ echo "hello from CLI" | v vc -join ab12
```

**Options:**

| Option | Description |
|--------|-------------|
| `-new` | Create a random channel (default) |
| `-join` | Join a channel (optionally pass code as argument) |
| `-copy` | Auto-copy received text to clipboard |
| `-host` | Custom server host (default: `https://meimingzi.top`) |
| `-h` | Show help |

**Interactive commands (during session):**

| Command | Action |
|---------|--------|
| `~help` | Show available commands |
| `~refresh` | Poll for new messages now |
| `~code` | Show the short code again |
| `~url` | Show link + QR code again |
| `~quit` | Exit session |

QR code is rendered natively in the terminal (no external dependencies).
Clipboard auto-copy uses the system clipboard (xclip/wl-clipboard/pbcopy).
Empty line or Ctrl-C exits the session.

### gencm - Generate Commit Message

Generate a Conventional Commits message from your git changes using an
OpenAI-compatible AI model. Handles large changesets (dozens or hundreds
of files) by condensing diffs per-file while preserving structure.

**Short command:** `gc` (alias for `gencm`)

```bash
# Generate from staged changes (git diff --cached)
$ v gencm
📦 Generating commit message (gpt-4o-mini)...

feat(gcm): add AI commit message generator

# Stage all changes then generate
$ v gencm -add

# Generate and copy to clipboard (skip menu)
$ v gencm -copy

# Use unstaged changes (git diff)
$ v gencm -u

# Use all changes vs HEAD (git diff HEAD)
$ v gencm -a

# Generate for a project in another directory
$ v gencm -C ~/projects/myapp
# (or just pass the directory as a positional argument)
$ v gencm ~/projects/myapp -a

# Generate in Chinese / English (one-shot, does not change saved config)
$ v gencm -zh
$ v gencm -en

# Read the diff from a pipe instead of running git
$ git diff --cached | v gencm
```

**Options:**

| Option | Description |
|--------|-------------|
| `-add` | Stage all changes (`git add .`) before generating |
| `-u` | Use unstaged changes (`git diff`) |
| `-a` | Use all changes vs HEAD (`git diff HEAD`) |
| `-C <path>` | Run as if git was started in `<path>` (default: current directory) |
| `<path>` | Shorthand: a bare directory path is treated as `-C <path>` |
| `-lang` | Commit message language: `en`, `zh`, or custom text (default: `en`) |
| `-en` | Generate in English (one-shot, does not change saved config) |
| `-zh` | Generate in Chinese (one-shot, does not change saved config) |
| `-pipe` | Read diff from stdin/pipe instead of running git (auto-detected) |
| `-copy` | Copy to clipboard (skips interactive menu in non-pipe mode) |
| `-h` | Show help |

All flags are independent and can appear in any order.

**Configuration** - add a `[gcm]` section to `~/.v_tools/settings.ini`:

```ini
[gcm]
api_key = sk-xxx
base_url = https://api.openai.com/v1
model = gpt-4o-mini
lang = en
```

`base_url` and `model` are optional and default to the values above. Any
OpenAI-compatible endpoint works. Diffs longer than 50000 characters are
condensed per-file before the API call to stay within the model's token
limit. Large changesets preserve file-level structure: every file's
header and hunk headers survive, only verbose content within each file
is trimmed. A `git diff --stat` summary is always included so the model
sees the full scope even when the diff is condensed. Transient API
failures (empty response, timeout, 5xx) are retried automatically.

**Commit message language** - `lang` controls the output language:

| Value | Effect |
|------|--------|
| `en` | English (default) |
| `zh` | Chinese |
| (any text) | Custom instruction, e.g. `Write in Japanese` |

On first run in interactive mode, you'll be prompted to pick. Re-run the
setup at any time with a bare `-lang`:

```bash
$ v gencm -lang              # Show current language and re-run setup
$ v gencm -lang zh           # Set to Chinese (persists to config)
$ v gencm -lang "Write in Japanese"  # Custom instruction
$ v gencm -zh                # One-shot Chinese (does not save config)
$ v gencm -en                # One-shot English (does not save config)
```

**Interactive menu** (non-pipe mode only): after generating a commit message,
choose an action:

| Choice | Action |
|--------|--------|
| `1` or `Enter` | Copy to clipboard (default) |
| `2` | Commit with the message |
| `3` | Commit and push |
| `4` | Do nothing |

Pipe mode and the `-copy` flag skip the menu - they just print the message
(or print + copy).

## Development

### Project Structure

```
v/
├── main.go              # Entry point and plugin orchestration
├── Makefile             # build / test / release targets (owns the version ldflags)
├── cmd/
│   └── install.sh       # Installation script for Linux/macOS/Termux
├── service/
│   ├── plugin.go        # Plugin registry and PluginTemplate interface
│   └── help.go          # Help() output; VVersion (injected at link time)
├── plugin/
│   ├── pwd/             # pwd command implementation
│   ├── tt/              # timestamp converter implementation
│   ├── json2excel/      # JSON to Excel converter
│   ├── translate/       # Translation service
│   ├── genpwd/          # Random password generator
│   ├── jv/              # JSON viewer
│   ├── diff/            # Side-by-side diff viewer
│   ├── cp/              # Copy to clipboard (pipe-friendly)
│   ├── codec/           # Encode/Decode utility (base64, url, hex, html, unicode)
│   ├── qr/              # Terminal QR codes, PNG preview and export
│   ├── vc/              # v-connection: multi-device text sharing
│   └── gcm/             # AI commit message generator (command: gencm)
└── setting/
    └── ini.go           # Configuration management
```

### Adding a New Plugin

1. Create a new directory under `plugin/`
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
    GetArgs() map[string]string
    GetAuthor() string
}
```

3. Register your plugin in `service/plugin.go`
4. Follow the flag conventions above — in particular, always handle `-h`

### Build Commands

The version reported by `v -version` is injected at link time. It is `dev` for
local builds and the release tag for published binaries.

```bash
make build                    # dev build
make build VERSION=0.0.6      # inject a specific version
make test                     # go vet ./... && go test ./...
make release VERSION=0.0.6    # cross-compile all platforms into ./output
make help                     # list targets

go build -o v .               # plain build; reports "dev"
```

Note the build target is `.`, not `main.go` — the root package spans several files.

### Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

## License

GNU GPL v3 - see LICENSE file for details.

## Author

Created by vst93
