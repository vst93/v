# Side-by-side Diff Viewer

[English](diff.md) · [简体中文](../zh/diff.md) · [All commands](../../README.md)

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

---

[← All commands](../../README.md) · [简体中文](../zh/diff.md)
