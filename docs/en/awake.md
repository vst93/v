# Prevent System Sleep

[English](awake.md) · [简体中文](../zh/awake.md) · [All commands](../../README.md)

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

---

[← All commands](../../README.md) · [简体中文](../zh/awake.md)
