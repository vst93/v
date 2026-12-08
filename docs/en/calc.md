# Expression Calculator

[English](calc.md) · [简体中文](../zh/calc.md) · [All commands](../../README.md)

Evaluate mathematical expressions from the command line, or explore them in a
full-screen TUI. `calculator` is an alias.

```bash
# Evaluate directly
$ v calc -e '2 + 2'
2 + 2 = 4

# Functions, powers, constants
$ v calc -e 'sqrt(16) + 2^3'
sqrt(16) + 2^3 = 12

$ v calc -e 'sin(pi/2)'
sin(pi/2) = 1

$ v calc -e '(10 + 5) * 2 / 3'
(10 + 5) * 2 / 3 = 10

$ v calc -e 'log(100) + ln(e^2)'
log(100) + ln(e^2) = 4

# Interactive TUI
$ v calc
```

## Options

| Option | Description |
|--------|-------------|
| `-e '<expr>'` | Evaluate an expression and print the result |
| `-h` | Show help |

With no arguments, `v calc` opens the interactive TUI.

## Supported syntax

| Category | Items |
|----------|-------|
| Operators | `+` `-` `*` `/` `%` (modulo) `^` (power) |
| Functions | `sin` `cos` `tan` `sqrt` `abs` `log` (base 10) `ln` `exp` `floor` `ceil` `round` |
| Constants | `pi`, `e` |
| Grouping | `( )` |

Precedence, highest to lowest: parentheses → functions → `^` (right-associative,
so `2^3^2 = 512`) → `* / %` → `+ -`.

## TUI keys

| Key | Action |
|-----|--------|
| `Enter` | Evaluate the expression |
| `Ctrl+L` | Clear the input |
| `Ctrl+C` | Quit |

The TUI keeps the last five results as history and shows errors inline.

## Notes

- Trigonometric functions take **radians**: `sin(pi/2) = 1`, `sin(90) ≈ 0.894`.
- `pi` and `e` are replaced with their values before parsing.
- Results are `float64`; integers print without a decimal part, and decimals are
  shown to at most six significant digits.
- Division by zero, invalid function arguments (negative square root, log of a
  non-positive number), mismatched parentheses, and unknown functions are
  reported as errors.

---

[← All commands](../../README.md) · [简体中文](../zh/calc.md)
