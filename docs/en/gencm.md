# Generate Commit Message

[English](gencm.md) · [简体中文](../zh/gencm.md) · [All commands](../../README.md)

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
| `-maxdiff <n>` | Diff budget sent to the model, in estimated tokens (default: 12000) |
| `-maxtok <n>` | Output tokens reserved for the commit message (default: 800) |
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
OpenAI-compatible endpoint works.

### Large changesets and token budgets

Input and output are budgeted in tokens instead of trusting the provider to
truncate gracefully:

| Key | Default | Meaning |
|-----|---------|---------|
| `max_input_tokens` | `12000` | Budget for the whole prompt (stat + diff) |
| `max_output_tokens` | `800` | Reservation for the commit message |

Condensing runs from least to most destructive:

1. **Skip noise files** - `go.sum`, lock files, `*.min.js`, sourcemaps,
   `vendor/`, `node_modules/`, `dist/`. If the exclusions leave nothing (a
   `go.sum`-only commit, say), the unfiltered diff is used instead.
2. **Drop extra context lines** - an over-budget diff is re-fetched with
   `git diff -U1`, which usually saves 30-40%.
3. **Condense per file** - each hunk keeps 4 added and 4 deleted lines plus a
   `... [more changes trimmed]` marker.
4. **Too many files** - the payload switches to totals plus the most-changed
   files, instead of one header line per file (which shows the model no actual
   changes).
5. **Cap the stat** - it gets about a sixth of the input budget, so thousands
   of file names cannot crowd out the changes themselves.

`finish_reason: length` is no longer a hard failure: the request is retried up
to twice with a smaller diff (and a doubled output budget once the diff is at
its floor). If the model still only manages half a sentence, the partial
message is printed with a warning instead of being discarded.

Every cut lands on a line boundary and never splits a UTF-8 character.

Transient failures (empty response, timeout, 5xx) are retried automatically;
`401/403` and `content_filter` are treated as fatal and returned immediately.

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

---

[← All commands](../../README.md) · [简体中文](../zh/gencm.md)
