# 并排对比查看器

[English](../en/diff.md) · [简体中文](diff.md) · [所有命令](../../README.zh-CN.md)

交互式文本对比工具，支持词级内联高亮。可比较文件、剪贴板、管道输入，也提供
粘贴模式用于临时对比。

```bash
# 比较两个文件（交互式 TUI）
$ v diff -left file1.txt -right file2.txt

# 文件与剪贴板比较
$ v diff -left file.txt -clip

# 管道输入与文件比较
$ echo 'hello' | v diff -right file.txt

# 粘贴模式：直接在 TUI 里粘贴左右文本
$ v diff

# 输出内联 unified diff（不进入 TUI）
$ v diff -left a.txt -right b.txt -inline
```

## 参数

| 参数 | 说明 |
|------|------|
| `-left <path>` | 左侧文件路径 |
| `-right <path>` | 右侧文件路径 |
| `-clip` | 读取剪贴板作为一个输入源 |
| `-pipe` | 从 stdin/管道读取（自动检测，作为左侧） |
| `-inline` | 输出 unified diff 到 stdout（不进入 TUI） |
| `-raw` | 纯文本输出（配合 `-inline`，不带颜色） |
| `-h` | 显示帮助 |

## 对比查看器按键

| 按键 | 操作 |
|------|------|
| `↑↓` / `j` `k` | 上下移动 |
| `n` / `N` | 下一个 / 上一个差异块 |
| `/` | 搜索（输入后 Enter 跳转） |
| `c` | 只显示变更行 |
| `a` | 显示所有行 |
| `e` | 编辑（返回粘贴模式） |
| `q` | 退出 |

## 粘贴模式按键

| 按键 | 操作 |
|------|------|
| `Tab` | 切换左右面板 |
| `Ctrl-A` | 全选 |
| `Ctrl-C` / `X` / `V` | 复制 / 剪切 / 粘贴 |
| `Ctrl-Z` / `Y` | 撤销 / 重做 |
| `Shift`+方向键 | 选择文本 |
| `Ctrl`+`←`/`→` | 按词移动 |
| `Ctrl-D` | 计算差异 |
| `Esc` | 退出 |

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/diff.md)
