# 定时关机 / 重启

[English](../en/shutdown.md) · [简体中文](shutdown.md) · [所有命令](../../README.zh-CN.md)

按秒数或小时设置倒计时，到时关机或重启。执行真正的系统命令前会有一个默认
10 秒的安全倒计时，期间可以按 `Ctrl+C` 取消。

```bash
# 60 秒后关机（再加默认 10 秒安全倒计时）
$ v shutdown 60

# 2 小时后重启
$ v shutdown -hours 2 -reboot

# 显式指定秒数
$ v shutdown -seconds 30

# 放到后台挂起，不占用当前终端
$ v shutdown 600 -background

# 取消已安排的关机/重启（前台或后台都适用）
$ v shutdown -cancel
```

## 参数

| 参数 | 说明 |
|------|------|
| `<seconds>` | 位置参数，秒数（支持小数，也支持 `30s`、`5m` 等写法） |
| `-seconds <n>` | 按秒数设置延迟 |
| `-hours <n>` | 按小时设置延迟（支持小数，如 `1.5`） |
| `-grace <seconds>` | 执行系统命令前的安全倒计时，默认 10 秒（`0` 表示关闭） |
| `-reboot` | 变为重启（也接受 `-restart`） |
| `-background`、`-bg` | 后台运行倒计时并立即返回 |
| `-cancel` | 取消由 `v shutdown` 启动的定时任务 |
| `-h` | 显示帮助 |

## 行为说明

- **默认前台运行** — 倒计时在当前终端显示，按 `Ctrl+C` 可随时取消；取消后
  不会执行任何系统命令。
- **最终安全倒计时** — 用户设置的延迟结束后，再倒数 10 秒才真正执行关机/重启。
- **后台模式** — 任务脱离终端运行，日志写入 `~/.v_tools/shutdown.log`，
  PID 记录在 `~/.v_tools/shutdown.pid`，可用 `v shutdown -cancel` 终止。
- **平台探测** — 倒计时开始前会探测当前系统是否有可用的关机命令；如果系统
  不支持，会直接给出明确说明并退出，不会进入倒计时。

## 平台支持

| 平台 | 探测命令 |
|------|----------|
| macOS | `shutdown -h now` / `shutdown -r now` |
| Linux | `shutdown` → `systemctl poweroff`/`reboot` → `poweroff`/`reboot` |
| Windows | `shutdown.exe /s /t 0` / `/r /t 0` |
| Android | `svc power shutdown` / `svc power reboot`（通常需要 root） |
| 其他 | 找不到命令时明确提示不支持 |

关机/重启通常需要管理员或 root 权限；如果执行失败，会输出系统命令的错误信息。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/shutdown.md)
