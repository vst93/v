# Terminal theme for TUI plugins

[English](terminal-theme.md) · [简体中文](../zh/terminal-theme.md) · [All commands](../../README.md)

The interactive TUIs (`jv`, `codec`, `diff`, `genpwd`) share a theme engine
(`internal/theme`): they detect a light vs dark terminal — OSC 11 query first
(VS Code, iTerm2, Alacritty, kitty, WezTerm, …), `COLORFGBG` as fallback,
`V_THEME=light|dark` as a manual override — and pick matching accent,
panel, selection and status colors. New plugin TUIs should call
`theme.Init(true)` + `theme.ApplyTView()` at startup and take colors from
`theme.Current()` instead of hardcoding them.

---

[← All commands](../../README.md) · [简体中文](../zh/terminal-theme.md)
