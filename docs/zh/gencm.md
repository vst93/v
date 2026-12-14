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
| `-maxdiff <n>` | 发给模型的 diff 预算，单位为估算 token（默认 12000） |
| `-maxtok <n>` | 为提交信息预留的输出 token（默认 800） |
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

### 大变更集与 token 预算

输入和输出两侧都按 token 显式预算，不再依赖服务商自行截断：

| 键 | 默认值 | 说明 |
|----|--------|------|
| `max_input_tokens` | `12000` | 整份 prompt（stat + diff）的预算 |
| `max_output_tokens` | `800` | 为提交信息预留的输出预算 |

压缩顺序（从最不影响信息的开始）：

1. **跳过噪音文件** —— `go.sum`、各类 lock 文件、`*.min.js`、sourcemap、`vendor/`、`node_modules/`、`dist/`。若排除后 diff 变空（例如只改了 `go.sum`），会自动退回完整 diff。
2. **丢弃多余上下文行** —— 超预算时用 `git diff -U1` 重新取，通常省 30–40%。
3. **按文件压缩** —— 每个 hunk 保留 4 条新增 + 4 条删除，并插入 `... [more changes trimmed]` 标记。
4. **文件太多时** —— 换成「总计 + 改动最大的文件」的排布，而不是每个文件只留一行头（那样模型看不到任何实际改动）。
5. **stat 单独限流** —— 约占用输入预算的 1/6，避免上千个文件名挤掉改动本身。

`finish_reason: length` 不再直接报错：会用更小的 diff（并在输入已到底时翻倍
输出预算）自动重试最多两次；如果模型始终只能吐出半句，则打印警告并原样给出
该片段，而不是丢掉它。

所有截断都在行边界进行，不会切坏 UTF-8 字符。

瞬时 API 失败（空响应、超时、5xx）会自动重试；`401/403` 与
`content_filter` 属于不可重试错误，直接返回。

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
