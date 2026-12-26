# Scheduled Shutdown / Restart

[English](shutdown.md) · [简体中文](../zh/shutdown.md) · [All commands](../../README.md)

Schedule a system shutdown or restart after a countdown. The delay can be given
in seconds or hours, and a final 10-second safety countdown always runs before
the system command executes, so you can press `Ctrl+C` to cancel.

```bash
# Shut down after 60 seconds (+ the default 10s safety countdown)
$ v shutdown 60

# Restart after 2 hours
$ v shutdown -hours 2 -reboot

# Use seconds explicitly
$ v shutdown -seconds 30

# Run the countdown in the background and keep using the terminal
$ v shutdown 600 -background

# Cancel a scheduled shutdown/restart (foreground or background)
$ v shutdown -cancel
```

## Options

| Option | Description |
|--------|-------------|
| `<seconds>` | Positional delay in seconds (decimals allowed, e.g. `60`, `30s`, `5m`) |
| `-seconds <n>` | Delay in seconds |
| `-hours <n>` | Delay in hours (decimals allowed, e.g. `1.5`) |
| `-grace <seconds>` | Final safety countdown before executing the system command (default `10`; `0` disables) |
| `-reboot` | Restart instead of shutting down (`-restart` is accepted) |
| `-background`, `-bg` | Detach the countdown into the background and return immediately |
| `-cancel` | Cancel a scheduled shutdown/restart started by `v shutdown` |
| `-h` | Show help |

## Behavior

- **Foreground by default** — the countdown runs in the current terminal and
  `Ctrl+C` cancels it. Nothing is executed if you cancel during either the
  requested delay or the final safety countdown.
- **Final safety countdown** — after the requested delay, a 10-second countdown
  runs before the system command is invoked.
- **Background mode** — the worker is detached from the terminal, logs to
  `~/.v_tools/shutdown.log`, records its PID in `~/.v_tools/shutdown.pid`, and
  can be stopped with `v shutdown -cancel`.
- **Platform probing** — before any countdown starts, the plugin checks that the
  current system has a usable shutdown command. If none is found, it reports a
  clear error and does not start a countdown.

## Platform support

| Platform | Command probed |
|----------|----------------|
| macOS | `shutdown -h now` / `shutdown -r now` |
| Linux | `shutdown` → `systemctl poweroff`/`reboot` → `poweroff`/`reboot` |
| Windows | `shutdown.exe /s /t 0` / `/r /t 0` |
| Android | `svc power shutdown` / `svc power reboot` (usually requires root) |
| Other | Reported as unsupported if no command is available |

System shutdown/restart usually requires administrator/root privileges; if the
system command fails, the error output is shown.

---

[← All commands](../../README.md) · [简体中文](../zh/shutdown.md)
