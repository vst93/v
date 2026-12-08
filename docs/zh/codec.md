# 编解码工具

[English](../en/codec.md) · [简体中文](codec.md) · [所有命令](../../README.zh-CN.md)

使用 Base64、Base32、URL、Hex、HTML 或 Unicode 对文本进行编码和解码。

**短命令：** `cc`

```bash
# 交互式 TUI（无参数）
$ v codec

# Base64 编码
$ v codec -b64 "Hello World"
SGVsbG8gV29ybGQ=

# Base64 解码
$ v cc -b64d "SGVsbG8gV29ybGQ="
Hello World

# URL 编码
$ v codec -url "hello world&foo=bar"
hello+world%26foo%3Dbar

# Hex 编码
$ v codec -hex "Hello"
48656c6c6f

# HTML 转义
$ v codec -html '<a href="x">test</a>'
&lt;a href=&#34;x&#34;&gt;test&lt;/a&gt;

# Unicode 转义（通过代理对支持 emoji）
$ v codec -uni "你好"
\u4f60\u597d

# 管道输入
$ echo "Hello" | v codec -b64
SGVsbG8K

# 复制结果到剪贴板 / 写入文件
$ v codec -b64 "secret" -copy
$ v codec -b64 "secret" -out secret.txt
```

## 模式

| 参数 | 说明 | 参数 | 说明 |
|------|------|------|------|
| `-b64` | Base64 编码 | `-b64d` | Base64 解码 |
| `-b32` | Base32 编码 | `-b32d` | Base32 解码 |
| `-url` | URL 编码（百分号编码） | `-urld` | URL 解码 |
| `-hex` | Hex 编码 | `-hexd` | Hex 解码 |
| `-html` | HTML 转义 | `-htmld` | HTML 反转义 |
| `-uni` | Unicode 转义（非 ASCII 转 `\uXXXX`） | `-unid` | Unicode 反转义 |

## 参数

| 参数 | 说明 |
|------|------|
| `-file <path>` | 从文件读取 |
| `-clip` | 从剪贴板读取 |
| `-pipe` | 从管道/stdin 读取（自动检测） |
| `-out <path>` | 把结果写入文件 |
| `-copy` | 复制结果到剪贴板 |
| `-tui` | 交互式 TUI（无模式时也是默认） |
| `-h` | 显示帮助 |

输入优先级：管道 > 文件 > 参数 > 剪贴板。

## 交互式 TUI

`v codec` 不带参数时进入 TUI，完全支持鼠标和触控：

| 按键 / 鼠标 | 操作 |
|-------------|------|
| 点击 / 轻触 | 选择编解码器或模式、定位光标、按下按钮 |
| 拖动 | 在输入区选择文本 |
| 滚轮 | 滚动输入或输出 |
| `Tab` / `Shift+Tab` | 切换焦点：输入 → 编解码器 → 模式 → 输出 → 按钮 |
| `↑` `↓` | 改变选择（列表获得焦点时） |
| `1`-`6` | 快速选择编解码器（编解码器列表获得焦点时） |
| `e` / `d` | 编码 / 解码（模式列表获得焦点时） |
| `Ctrl-C` / `Ctrl-X` / `Ctrl-V` | 在输入区复制 / 剪切 / 粘贴（系统剪贴板） |
| `Ctrl-Z` / `Ctrl-Y` | 在输入区撤销 / 重做 |
| `y` / `Ctrl-Y` | 复制输出到剪贴板 |
| `Ctrl-R` | 交换：把输出作为新输入，并翻转编码↔解码 |
| `Ctrl-L` | 清空输入 |
| `Esc` | 退出 |

转换是实时的——输入时输出同步更新。解码错误会显示在输出框中，而不是静默清空。
终端宽度小于 64 列时，编解码器/模式列会移到编辑器上方，避免被裁切。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/codec.md)
