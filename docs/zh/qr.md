# 二维码生成器

[English](../en/qr.md) · [简体中文](qr.md) · [所有命令](../../README.zh-CN.md)

从文本或 URL 生成二维码。默认在终端打印紧凑的字符二维码；`-terminal` 在终端内
显示图片，`-image` 用系统图片查看器预览 PNG，`-save` 保存到系统下载目录。
别名 `qrcode`。

```bash
# 在终端打印二维码
$ v qr "https://example.com"

# 编码管道输入（不追加换行）
$ printf '%s' '你好，世界' | v qr

# 用默认图片查看器打开 PNG
$ v qr "hello" -image

# 在终端内显示图片
$ v qr "hello" -terminal

# 终端内显示并同时保存到下载目录
$ v qr "hello" -terminal -save

# 保存 PNG 到下载目录（文件名 qr_<date>_<time>_<suffix>.png）
$ v qr "hello" -save

# 保存并预览 512×512 PNG
$ v qr "hello" -save -image -size 512

# 编码文本文件并写出 PNG 到指定路径
$ v qr -file text.txt -out ./qr.png

# 编码剪贴板文本
$ v qr -clip
```

## 参数

| 参数 | 说明 |
|------|------|
| `-terminal` | 在支持的终端内显示图片；不支持时回退为字符二维码 |
| `-protocol <name>` | `auto`（默认）、`iterm2`、`kitty` 或 `text`；隐含 `-terminal` |
| `-image` | 用系统图片查看器预览 PNG |
| `-save` | 保存 PNG 到系统下载目录 |
| `-out <path>` | 保存 PNG 到指定路径；覆盖 `-save` 的目标 |
| `-size <px>` | PNG 宽高（默认 256，最大 4096；必须能容纳二维码） |
| `-file <path>` | 从文件读取文本（支持 `~`） |
| `-clip` | 读取剪贴板文本（无输入时也是默认） |
| `-pipe` | 读取管道/stdin 文本（自动检测） |
| `-raw` | 打印不带 ANSI 颜色的字符二维码 |
| `-h`, `-help`, `--help` | 显示帮助 |

输入优先级：管道 > 文件 > 位置参数文本 > 剪贴板。文本按原样编码，包括空白和
换行。URL 作为文本编码，即编码 URL 本身。所有图片均为 PNG，带白色静区、中等
纠错级别。`-size` 只影响 PNG 输出。

终端图片在 iTerm2、WezTerm 和 VS Code 中使用 iTerm2 协议，在 Kitty 和 Ghostty
中使用 Kitty 协议。VS Code 需在设置中开启
`"terminal.integrated.enableImages": true`。检测基于终端环境变量；如果已识别的
终端关闭了图片支持，请开启它或使用 `-protocol text`。其他兼容终端可显式指定
`-protocol iterm2` 或 `-protocol kitty`。Apple Terminal 和未识别的终端会回退为
字符二维码。`-raw` 和重定向输出始终使用文本，而不是图片控制序列。

`-terminal` 直接发送图片，不创建文件。`-size` 设置其像素尺寸（默认 256）；加上
`-save` 或 `-out` 可同时保留 PNG。tmux 和 GNU Screen 在 auto 模式下使用文本。
如需 tmux 图片直通，请开启 `set -g allow-passthrough on` 并显式选择外层终端的
协议。

仅预览会创建一个临时 PNG，并保留在系统临时目录中，以便命令退出后查看器仍能读取。
`-image` 与 `-save` 或 `-out` 组合时，预览的是已保存的文件。预览需要桌面图片
查看器（macOS 的 `open`、Windows 的 `rundll32`、Linux 的 `xdg-open` 或 Android
的 `termux-open`）。保存无需桌面环境。下载目录默认 `~/Downloads`，Linux 遵循
XDG 下载目录，Android 有 Termux 时使用 `~/storage/downloads`。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/qr.md)
