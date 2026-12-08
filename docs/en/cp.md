# Copy to Clipboard

[English](cp.md) · [简体中文](../zh/cp.md) · [All commands](../../README.md)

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

---

[← All commands](../../README.md) · [简体中文](../zh/cp.md)
