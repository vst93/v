# JSON Viewer

[English](jv.md) · [简体中文](../zh/jv.md) · [All commands](../../README.md)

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

---

[← All commands](../../README.md) · [简体中文](../zh/jv.md)
