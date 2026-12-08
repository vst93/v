# Launch Codex with a Pi model

[English](lcwpm.md) · [简体中文](../zh/lcwpm.md) · [All commands](../../README.md)

`lcwpm` and its alias `lc` read Pi's model configuration on each invocation.
The inline picker searches by provider, name, or model ID. Use the arrow keys
and Enter to select a model, then choose a thinking level and press Enter to
launch. Esc goes back from the thinking menu and closes the model picker.
Ctrl+C exits either screen. Ctrl+P probes a selected Completions endpoint
after confirmation. The probe sends a small Responses request that may incur
charges.

```bash
v lc
v lc list
v lc doctor
v lc --config "~/Pi profiles/models.json" list
v lc provider/model -- resume --last
v lc provider/model -- exec "Summarize this repository"
```

Configuration lookup checks `--config`, then `PI_CODING_AGENT_DIR/models.json`,
then `~/.pi/agent/models.json`. Static credentials come from the adjacent
`auth.json`, the provider's configured key, or its official environment
variables. The embedded Pi 1.8.0 catalog supplies metadata for explicitly
configured providers. `list` and `doctor` run offline.

`list` groups models by launch status instead of repeating the status on every
row. Each group shows the first five models and points at `-all` for the rest:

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

`doctor` adds the part the picker cannot show: which fields come from your
`models.json` and which are filled in from Pi's catalog. `E` is explicit, `I`
is inherited from the provider block, `B` is built-in catalog metadata, and `·`
is a default or an unresolved field. Models that resolve the same way share one
record, so the section stays short even with hundreds of models:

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

Both modes size their columns to the terminal, fall back to 80 columns when
output is piped, and truncate long names with `…` instead of wrapping.

The picker uses the shared `~/.v_tools/settings.ini` file under `[lcwpm]`.
`Ctrl+L` switches English and Chinese. It remembers the last launched
`provider/model` there and highlights it on the next launch. `--lang en`
and `--lang zh` set the saved language without opening the picker. The saved
language alone decides the output language of `list`, `doctor` and the picker;
`LANG` and `LC_ALL` are ignored, and no saved value means English.

Responses protocol, endpoint, credentials and required model fields determine
launch eligibility. Pi reasoning metadata and differences in sampling and
request behavior appear in `doctor` as warnings. Codex uses its configured
reasoning effort by default. The picker offers the levels that map from
Pi's Responses defaults or `thinkingLevelMap` to a Codex effort. Known
models also use the bundled Codex model catalog to filter the choices.
For a direct launch, use `v lc --thinking high provider/model`. When the
level has no compatible mapping, Codex uses its configured effort.

Launch support requires native Codex CLI 0.174.0 on Linux or macOS. The
launcher replaces its process with Codex at the same PID and uses Codex's
embedded server. The session runs in the existing directory with the user's
Codex home, permissions and session history. Credential values enter Codex
through per-process environment variables. See `v lc doctor` for model
compatibility and the Codex executable path.

Codex sub-agents start from the parent thread's effective model and
model-provider configuration. This means a sub-agent inherits the provider
selected by `lc`, including the injected URL, protocol and request headers.
Codex's `agents.default_subagent_model`, an explicit `spawn_agent` model,
or an agent role can select another model. The provider context remains the
parent provider, so the selected model must be accepted by that endpoint.

---

[← All commands](../../README.md) · [简体中文](../zh/lcwpm.md)
