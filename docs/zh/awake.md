# 阻止系统休眠

[English](../en/awake.md) · [简体中文](awake.md) · [所有命令](../../README.zh-CN.md)

让电脑保持唤醒，并显示一个平静的全屏状态界面。按 `q`、`Esc` 或 `Ctrl-C` 退出，
也可以用 `-d` 设置自动结束时间。

```bash
# 一直保持唤醒，直到手动中断
$ v awake

# 保持唤醒 30 分钟
$ v awake -d 30m
```

## 参数

| 参数 | 说明 |
|------|------|
| `-d <duration>` | 自动退出前的时长，例如 `30m`、`2h`（也支持 `--duration`） |
| `-h` | 显示帮助 |

## 平台机制

插件在各平台使用原生机制：macOS 的 `caffeinate`、Linux 的 `systemd-inhibit`、
Windows 的 `SetThreadExecutionState`。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/awake.md)
