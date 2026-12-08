# Encode/Decode Utility

[English](codec.md) · [简体中文](../zh/codec.md) · [All commands](../../README.md)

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

---

[← All commands](../../README.md) · [简体中文](../zh/codec.md)
