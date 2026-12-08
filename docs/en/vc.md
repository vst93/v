# v-connection

[English](vc.md) · [简体中文](../zh/vc.md) · [All commands](../../README.md)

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

---

[← All commands](../../README.md) · [简体中文](../zh/vc.md)
