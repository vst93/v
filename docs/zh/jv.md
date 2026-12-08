# JSON 查看器

[English](../en/jv.md) · [简体中文](jv.md) · [所有命令](../../README.zh-CN.md)

编辑器风格的 JSON 查看器（类似 utools）：行号、语法高亮、代码折叠、搜索面板、
路径过滤栏、鼠标/触控板平滑滚动，以及带降级处理的文本编辑——JSON 无效时也能用。

```bash
# 交互式查看（输入来自剪贴板）
$ v jv

# 格式化（美化）JSON
$ v jv -f

# 压缩（最小化）JSON
$ v jv -c

# 直接把 JSON/文本作为位置参数
$ v jv -f '{"name":"jv"}'

# 从文件读取
$ v jv -file data.json

# 从 URL 读取
$ v jv -url https://api.example.com/data

# 格式化文件并复制结果
$ v jv -f -file data.json -copy

# 格式化文件并写到别处
$ v jv -f -file data.json -out pretty.json

# 管道输入
$ cat data.json | v jv
```

**模式：** `-f` 格式化 · `-c` 压缩 · `-e` 转义为 `\uXXXX` · `-u` 反转义 ·
`-tui`（或 `-i`）交互式查看器（默认）。

**参数：** `-sort` 排序键 · `-raw` 无颜色 · `-file <path>` · `-url <url>` ·
`-clip` · `-out <path>` · `-copy` · `-h`。

`jv` 出于历史原因保留短模式字母——注意这里的 `-c` 表示**压缩**而不是复制，
复制请用 `-copy`。写入 `-out` 或 `-copy` 时始终输出纯文本，不带 ANSI 颜色。

交互式查看器适配浅色和深色终端主题：直接查询终端（OSC 11；VS Code、iTerm2、
Alacritty、kitty、WezTerm 等支持），失败时回退到 `COLORFGBG`，并选择匹配的
光标行、选区、面板和帮助框颜色。若终端检测失败，可用 `V_THEME=light` 或
`V_THEME=dark` 强制指定。

输入优先级：管道 > `-file` > `-url` > 位置参数 > 剪贴板。

非 JSON 输入会以纯文本形式打开，可直接编辑；编辑成合法 JSON 后会自动恢复折叠、
路径查找和压缩复制等功能。

## 查看器按键与鼠标

| 按键 / 鼠标 | 操作 |
|-------------|------|
| `↑↓` / `j` `k` | 移动光标（`PgUp`/`PgDn` 翻页，`g`/`G` 首尾） |
| `Enter` / `Space` / `o` | 在光标处折叠 / 展开 |
| `h` / `l` | 折叠并跳到父级 / 展开 |
| `e` / `c` | 全部展开 / 折叠 |
| `i` | 内联编辑（`Esc` 完成，`Ctrl-Z`/`Ctrl-Y` 撤销/重做） |
| `I` | 用 `$EDITOR` 编辑（vim/vi/nano/notepad），保存后返回 |
| 编辑：`Shift`+方向键 | 选择文本（`Ctrl-A` 全选，`Ctrl-C`/`X`/`V` 复制/剪切/粘贴） |
| 编辑：`Ctrl`+`←`/`→` | 按词移动 |
| `f` | 重新格式化文档 |
| `/` 或 `Ctrl-F` | 搜索面板（`Enter` 下一个，`Shift-Enter` 上一个，`Alt-C` 区分大小写，`Alt-W` 整词，`Alt-R` 正则） |
| `n` / `N` / `F3` | 下一个 / 上一个匹配 |
| `Tab` | 过滤栏：`.key` `[0]` `["k"]` `.length` `.map(.k)` |
| `u` | 切换 `\uXXXX` 显示 |
| `F` / `M` / `E` | 复制格式化 / 压缩 / 压缩并转义的 JSON |
| `y` / `p` | 复制光标处的值 / 路径 |
| 滚轮 | 滚动视图（触控板平滑，光标不动） |
| 点击 | 选中行；双击选词并编辑；点行号栏箭头折叠；拖动选择文本；拖动滚动条 |
| `?` / `q` | 帮助 / 退出 |

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/jv.md)
