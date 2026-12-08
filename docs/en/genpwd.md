# Random Password Generator

[English](genpwd.md) · [简体中文](../zh/genpwd.md) · [All commands](../../README.md)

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

---

[← All commands](../../README.md) · [简体中文](../zh/genpwd.md)
