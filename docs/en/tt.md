# Timestamp Converter

[English](tt.md) · [简体中文](../zh/tt.md) · [All commands](../../README.md)

Convert between Unix timestamps and human-readable dates, or watch a live clock.
All formatted output uses China Standard Time (UTC+8).

```bash
# Current Unix timestamp (seconds)
$ v tt
1641038400

# Current Unix timestamp (milliseconds)
$ v tt -m
1765533341652

# Current date / time / datetime
$ v tt -date        # 2022-01-01
$ v tt -time        # 20:00:00
$ v tt -datetime    # 2022-01-01 20:00:00

# Live clock (Ctrl+C to exit)
$ v tt -live

# Convert date string to timestamp
$ v tt '2022-01-01 12:00:00'
1641038400

# Convert timestamp to date string
$ v tt 1641038400
2022-01-01 20:00:00

# Convert a timestamp with an explicit output shape
$ v tt 1641038400 -date
2022-01-01
```

## Options

| Option | Description |
|--------|-------------|
| `-m` | Use millisecond timestamps |
| `-date` | Current date, or convert a timestamp to `YYYY-MM-DD` |
| `-time` | Current time, or convert a timestamp to `HH:MM:SS` |
| `-datetime` | Current datetime, or convert a timestamp to `YYYY-MM-DD HH:MM:SS` |
| `-live` | Live-updating clock (Ctrl+C to exit) |
| `-h` | Show help |

With no arguments `v tt` prints the current timestamp. A numeric argument is
parsed as a timestamp; anything else is parsed as a date string.

---

[← All commands](../../README.md) · [简体中文](../zh/tt.md)
