# 生成提交信息

[English](../en/gencm.md) · [简体中文](gencm.md) · [所有命令](../../README.zh-CN.md)

根据 git 变更，调用 OpenAI 兼容模型生成 Conventional Commits 风格的提交信息。
面对大型变更集（几十到几百个文件）时，会按文件压缩 diff，同时保留整体结构。

**短命令：** `gc`（`gencm` 的别名）

```bash
# 从暂存区变更生成（git diff --cached）
$ v gencm
📦 Generating commit message (gpt-4o-mini)...

feat(gcm): add AI commit message generator

# 先暂存所有变更再生成
$ v gencm -add

# 生成并复制到剪贴板（跳过菜单）
$ v gencm -copy

# 使用未暂存的变更（git diff）
$ v gencm -u

# 使用相对 HEAD 的全部变更（git diff HEAD）
$ v gencm -a

# 为其他目录的项目生成
$ v gencm -C ~/projects/myapp
# 也可以直接把目录作为位置参数
$ v gencm ~/projects/myapp -a

# 一次性指定中文 / 英文（不修改已保存的配置）
$ v gencm -zh
$ v gencm -en

# 从管道读取 diff，而不是运行 git
$ git diff --cached | v gencm
```

## 参数

| 参数 | 说明 |
|------|------|
| `-add` | 生成前先执行 `git add .` |
| `-u` | 使用未暂存变更（`git diff`） |
| `-a` | 使用相对 HEAD 的全部变更（`git diff HEAD`） |
| `-C <path>` | 在指定目录执行 git（默认当前目录） |
| `<path>` | 简写：裸目录路径等价于 `-C <path>` |
| `-lang` | 提交信息语言：`en`、`zh` 或自定义文本（默认 `en`） |
| `-en` | 英文生成（一次性，不修改配置） |
| `-zh` | 中文生成（一次性，不修改配置） |
| `-pipe` | 从 stdin/管道读取 diff（自动检测） |
| `-copy` | 复制到剪贴板（非管道模式下跳过交互菜单） |
| `-h` | 显示帮助 |

所有参数互相独立，顺序任意。

## 配置

在 `~/.v_tools/settings.ini` 中添加 `[gcm]` 段：

```ini
[gcm]
api_key = sk-xxx
base_url = https://api.openai.com/v1
model = gpt-4o-mini
lang = en
```

`base_url` 和 `model` 可省略，默认为上面的值；任何 OpenAI 兼容端点都可以使用。
超过 50000 字符的 diff 会在调用前按文件压缩以控制 token。大型变更集保留文件级
结构：每个文件的头部和 hunk 头都会保留，只裁剪文件内冗长的内容。同时始终附带
`git diff --stat` 摘要，让模型即使面对压缩后的 diff 也能看到完整范围。瞬时 API
失败（空响应、超时、5xx）会自动重试。

## 提交信息语言

| 值 | 效果 |
|----|------|
| `en` | 英文（默认） |
| `zh` | 中文 |
| 任意文本 | 自定义指令，例如 `Write in Japanese` |

交互模式首次运行会提示选择。随时可用裸 `-lang` 重新设置：

```bash
$ v gencm -lang              # 显示当前语言并重新设置
$ v gencm -lang zh           # 设为中文（写入配置）
$ v gencm -lang "Write in Japanese"  # 自定义指令
$ v gencm -zh                # 一次性中文（不保存配置）
$ v gencm -en                # 一次性英文（不保存配置）
```

## 交互菜单

生成提交信息后（仅非管道模式），选择后续操作：

| 选项 | 操作 |
|------|------|
| `1` 或 `Enter` | 复制到剪贴板（默认） |
| `2` | 用该信息提交 |
| `3` | 提交并推送 |
| `4` | 什么都不做 |

管道模式和 `-copy` 会跳过菜单，直接打印（或打印并复制）。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/gencm.md)
