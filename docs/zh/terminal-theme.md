# TUI 插件的终端主题

[English](../en/terminal-theme.md) · [简体中文](terminal-theme.md) · [所有命令](../../README.zh-CN.md)

交互式 TUI（`jv`、`codec`、`diff`、`genpwd`）共用一套主题引擎
（`internal/theme`）：先通过 OSC 11 查询（VS Code、iTerm2、Alacritty、kitty、
WezTerm 等支持）判断终端是浅色还是深色，失败时回退到 `COLORFGBG`，并可用
`V_THEME=light|dark` 手动覆盖，然后选择匹配的强调色、面板色、选区色和状态色。
新插件的 TUI 应在启动时调用 `theme.Init(true)` + `theme.ApplyTView()`，并从
`theme.Current()` 取色，而不是硬编码颜色。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/terminal-theme.md)
