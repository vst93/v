# 用 Pi 模型启动 Codex

[English](../en/lcwpm.md) · [简体中文](lcwpm.md) · [所有命令](../../README.zh-CN.md)

`lcwpm`（别名 `lc`）每次运行都会读取 Pi 的模型配置。选择器支持按 provider、
名称或模型 ID 搜索：方向键加 Enter 选模型，再选思考等级并回车启动。Esc 从思考
菜单返回、再按关闭模型选择器，Ctrl+C 退出任一界面。Ctrl+P 在确认后探测选中的
Completions 端点，探测会发送一个小型 Responses 请求，可能产生费用。

```bash
v lc
v lc list
v lc doctor
v lc --config "~/Pi profiles/models.json" list
v lc provider/model -- resume --last
v lc provider/model -- exec "Summarize this repository"
```

配置查找顺序：`--config` → `PI_CODING_AGENT_DIR/models.json` →
`~/.pi/agent/models.json`。静态凭据来自相邻的 `auth.json`、provider 中配置的
key，或官方环境变量。内置的 Pi 1.8.0 目录为显式配置的 provider 提供元数据。
`list` 和 `doctor` 均离线运行。

`list` 按启动状态分组，而不是在每一行重复状态。每组显示前五个模型，并提示用
`-all` 查看其余：

```text
$ v lc list
Responses — launches directly (61)
  agentrouter/gpt-6-astra        GPT-6 Astra
  magpie-lan/auto-gpt-6-2-astra  Auto GPT-6.2 Astra
  … 56 more · v lc list -all

Completions — Ctrl+P probes Responses first (426)
  deepseek/deepseek-flash         DeepSeek V4.1 Flash
  … 421 more · v lc list -all

Not launchable — disabled — protocol unsupported by Codex (47)
  opencode/claude-fable-5  Claude Fable 5
  … 42 more · v lc list -all
```

`doctor` 补充选择器无法展示的信息：哪些字段来自你的 `models.json`，哪些由 Pi
目录填充。`E` 表示显式声明，`I` 表示继承自 provider 块，`B` 表示内置目录元数据，
`·` 表示默认值或未解析字段。解析结果相同的模型会合并为一条记录，因此即使有
数百个模型，输出也保持简短：

```text
$ v lc doctor
Pi models "~/.pi/agent/models.json" (default, catalog 1.8.0)
Pi credentials "~/.pi/agent/auth.json"
Native Codex "/usr/lib/openai-codex/bin/codex"
Codex version 0.174.0
Responses — launches directly (1)
  example/gpt-responses  GPT Responses

Completions — Ctrl+P probes Responses first (1)
  example/qwen-local  Qwen Local

E explicit · I inherited · B built-in · · default or unresolved
1 of 2 models declare their own fields; the rest use built-in Pi metadata.
1 models need no detail; the grouped list above is their whole record.

example/gpt-responses  compatible (static)
  api=E baseUrl=E name=E reasoning=E contextWindow=E maxTokens=E
  credential models.json
  Codex controls the output token limit
```

两种模式都会按终端宽度排版，输出到管道时回退到 80 列，过长的名称用 `…` 截断
而不换行。

选择器使用共享配置 `~/.v_tools/settings.ini` 的 `[lcwpm]` 段。`Ctrl+L` 切换
中英文。它会记住上次启动的 `provider/model`，下次打开时高亮显示。`--lang en`
和 `--lang zh` 直接保存语言而不打开选择器。`list`、`doctor` 和选择器的输出语言
只由保存的语言决定，忽略 `LANG` 和 `LC_ALL`，未保存时默认英文。

启动资格由 Responses 协议、端点、凭据和必填模型字段共同决定。Pi 的推理元数据
以及与 Codex 在采样、请求行为上的差异会在 `doctor` 中显示为警告。Codex 默认使用
自己配置的推理强度。选择器提供能从 Pi 的 Responses 默认值或 `thinkingLevelMap`
映射到 Codex effort 的等级；已知模型还会用内置 Codex 模型目录过滤选项。
直接启动时可写 `v lc --thinking high provider/model`；若该等级没有兼容映射，
Codex 使用自身配置的强度。

启动支持要求 Linux 或 macOS 上的原生 Codex CLI 0.174.0。启动器会在同一 PID 上
把进程替换为 Codex，并使用 Codex 内嵌的 server。会话在当前目录运行，沿用用户的
Codex home、权限和会话历史。凭据通过每进程环境变量传入 Codex。模型兼容性和
Codex 可执行文件路径见 `v lc doctor`。

Codex 子代理从父线程的有效模型和 model-provider 配置开始，因此会继承 `lc`
选中的 provider，包括注入的 URL、协议和请求头。Codex 的
`agents.default_subagent_model`、显式 `spawn_agent` 模型或 agent role 可以另选
模型，但 provider 上下文仍是父 provider，所选模型必须被该端点接受。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/lcwpm.md)
