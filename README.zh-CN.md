# v — 终端里的小工具集

[English](README.md) · **简体中文**

一个二进制文件，装下你总在重复手写的小工具：时间戳转换、JSON 查看、文本对比、
编解码、剪贴板、二维码、翻译、密码生成，外加 Codex 启动器和 AI 提交信息生成器。
Go 编写，跨平台，插件化。

```bash
v tt                        # 1765533341 -> 2025-12-12 15:15:41
v jv -file data.json        # 编辑器风格的 JSON 查看器
v qr "https://example.com"  # 直接在终端里出二维码
```

## 特性

- **一个二进制，多个工具** — 所有工具都是子命令：`v <command>`
- **跨平台** — macOS、Linux、Windows、Android/Termux
- **适合管道** — 读 stdin、写 stdout，可配合 `xargs`、`fzf` 使用
- **剪贴板友好** — `-clip` 读取，`-copy` 写入
- **参数统一** — 同名参数在所有插件里含义一致
- **插件架构** — 新增命令 = 一个目录 + 一行注册
- **自动更新** — `v update` 拉取最新版本并校验 SHA256

## 安装

### Homebrew（macOS）

```bash
brew install vst93/tap/v
```

### 安装脚本（Linux / macOS / Termux）

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/vst93/v/refs/heads/main/cmd/install.sh)"
```

### 从源码构建

```bash
git clone https://github.com/vst93/v.git
cd v
make build          # 或：go build -o v .
./v -h
./v -version        # 本地构建显示 "dev"，正式版本显示发布 tag
```

### 更新

`v update` 会检查最新的 GitHub Release，下载当前平台的安装包，校验 SHA256 后
替换正在运行的二进制文件。

```bash
v update
```

支持 macOS、Linux、Windows、Android/Termux 的官方 Release 安装。通过 Homebrew
安装的版本请用 Homebrew 升级，以免破坏包链接：

```bash
brew update && brew upgrade v
```

本地开发构建（`v -version` 显示 `dev`）无法原地更新，请改用官方安装脚本安装正式版本。

## 命令一览

每个命令都有独立文档页，包含示例、参数和快捷键。终端里执行
`v <command> -h` 也能看到同样的帮助。

### 编码与 AI

| 命令 | 别名 | 说明 |
|------|------|------|
| [`lcwpm`](docs/zh/lcwpm.md) | `lc` | 用 Pi 中配置的任意模型启动 Codex CLI——交互选择器、`list`、`doctor` |
| [`gencm`](docs/zh/gencm.md) | `gc` | 根据 git diff，调用 OpenAI 兼容模型生成 Conventional Commits 提交信息 |

### 文本与数据

| 命令 | 别名 | 说明 |
|------|------|------|
| [`jv`](docs/zh/jv.md) | — | 编辑器风格 JSON 查看器：折叠、搜索、路径过滤、内联编辑、格式化/压缩/转义 |
| [`json2excel`](docs/zh/json2excel.md) | `j2e` | JSON 转 Excel（`.xlsx`），支持点号路径取键和嵌套列展开 |
| [`diff`](docs/zh/diff.md) | — | 并排对比查看器，词级高亮；支持文件、剪贴板、管道和粘贴模式 |
| [`codec`](docs/zh/codec.md) | `cc` | Base64 / Base32 / URL / Hex / HTML / Unicode 编解码——命令行或实时 TUI |
| [`tr`](docs/zh/tr.md) | — | 通过有道、谷歌翻译、知网进行中英互译 |
| [`cp`](docs/zh/cp.md) | — | 复制文本到剪贴板；适合管道，可选去除空白 |

### 文件、终端与系统

| 命令 | 别名 | 说明 |
|------|------|------|
| [`pwd`](docs/zh/pwd.md) | — | 打印当前目录并复制到剪贴板 |
| [`save2file`](docs/zh/save2file.md) | `s2f` | 把剪贴板/管道/参数文本保存为带时间戳的文件并定位到文件 |
| [`qr`](docs/zh/qr.md) | `qrcode` | 终端二维码、终端内图片、PNG 预览与导出 |
| [`awake`](docs/zh/awake.md) | — | 阻止系统休眠，附带全屏状态显示 |
| [`shutdown`](docs/zh/shutdown.md) | — | 定时关机或重启，支持前台/后台倒计时与取消 |
| [`vc`](docs/zh/vc.md) | — | 通过频道在 CLI 和浏览器之间实时共享文本 |

### 日常小工具

| 命令 | 别名 | 说明 |
|------|------|------|
| [`tt`](docs/zh/tt.md) | — | Unix 时间戳与可读日期互转 |
| [`genpwd`](docs/zh/genpwd.md) | `gp` | 密码学安全的随机密码生成器，带交互 TUI |
| [`calc`](docs/zh/calc.md) | `calculator` | 支持函数和常量的表达式计算器，带 TUI |

### 内置命令

| 命令 | 说明 |
|------|------|
| `v update` | 更新到最新版本（见[更新](#更新)） |
| `v -h` | 列出所有命令 |
| `v -version` | 打印版本号 |

## 通用约定

这些参数在所有插件中含义一致：

| 参数 | 含义 |
|------|------|
| `-pipe` | 从管道/stdin 读取（自动检测，通常无需手动输入） |
| `-file <path>` | 从文件读取输入 |
| `-clip` | **读取**剪贴板作为输入 |
| `-url <url>` | 从 URL 读取输入 |
| `-out <path>` | 把结果写入文件 |
| `-copy` | 把结果**写入**剪贴板 |
| `-tui` | 交互式 TUI 模式 |
| `-raw` | 纯文本输出，不带颜色 |
| `-h` | 显示帮助 |

输入优先级：`-pipe` > `-file` > `-url` > 位置参数 > 剪贴板。

两个有据可查的例外：`jv` 保留了自己的短模式字母（`-f` `-c` `-e` `-u` `-i`）；
`diff` 因为有两个输入，使用 `-left`/`-right`。

- **配置** — 需要配置的插件共用 `~/.v_tools/settings.ini`（`[gcm]`、`[lcwpm]`、`[tr]` 等）。
- **终端主题** — 交互式 TUI 会自动识别浅色/深色终端。见
  [终端主题](docs/zh/terminal-theme.md)，可用 `V_THEME` 强制指定。
- **插件彼此独立** — 装一次，按需使用。

## 开发

### 目录结构

```
v/
├── main.go                 # 入口：配置、管道检测、别名、分发
├── Makefile                # build / test / release 目标（负责版本 ldflags）
├── cmd/install.sh          # Linux/macOS/Termux 安装脚本
├── service/
│   ├── plugin.go           # 插件注册表和 PluginTemplate 接口
│   └── help.go             # Help() 输出；VVersion（链接期注入）
├── setting/ini.go          # ~/.v_tools/settings.ini
├── update/                 # `v update` 实现
├── plugin/
│   ├── internal/theme/     # 共享的浅色/深色终端主题引擎
│   ├── lcwpm/              # 带 Pi 模型选择器的 Codex 启动器
│   ├── gcm/                # AI 提交信息生成器
│   ├── jv/                 # JSON 查看 / 格式化 / TUI
│   ├── json2excel/         # JSON -> Excel 转换
│   ├── diff/               # 并排对比查看器
│   ├── codec/              # 编解码工具
│   ├── cp/                 # 剪贴板复制
│   ├── tr/                 # 翻译服务
│   ├── pwd/                # 当前目录 + 剪贴板
│   ├── save/               # 文本保存为文件
│   ├── qr/                 # 二维码生成
│   ├── awake/              # 阻止休眠
│   ├── shutdown/           # 定时关机 / 重启
│   ├── tt/                 # 时间戳转换
│   ├── genpwd/             # 密码生成
│   ├── calc/               # 表达式计算器
│   ├── vc/                 # 多设备文本共享
│   └── template/           # 复制粘贴脚手架（未注册）
└── docs/
    ├── en/                 # 各命令文档（英文）
    └── zh/                 # 各命令文档（中文）
```

### 新增插件

1. 在 `plugin/` 下新建目录（或复制 `plugin/template/`）。
2. 实现 `PluginTemplate` 接口：

```go
type PluginTemplate interface {
    Init() error
    Run(args []string) error
    Stop() error
    GetName() string
    GetVersion() string
    GetDescription() string
    GetCommand() string
    GetAliases() []string
    GetArgs() map[string]string
    GetAuthor() string
}
```

3. 在 `service/plugin.go` 的 `Plugin.List()` 中注册。
4. 遵守通用参数约定，尤其要处理 `-h`。
5. 新增 `docs/en/<command>.md` 和 `docs/zh/<command>.md`，并在 `README.md`
   与 `README.zh-CN.md` 的命令表中互相链接。

### 构建与测试

`v -version` 报告的版本在链接期注入：本地构建为 `dev`，正式发布为发布 tag。

```bash
make build                    # 开发构建
make build VERSION=0.0.6      # 注入指定版本
make test                     # go vet ./... && go test ./...
make release VERSION=0.0.6    # 交叉编译所有平台到 ./output
make help                     # 列出所有目标
```

注意构建目标是 `.` 而不是 `main.go`——根包包含多个文件。

```bash
go test ./...
go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
```

## 许可证

GNU GPL v3 — 详见 [LICENSE](LICENSE)。

## 作者

[vst93](https://github.com/vst93)
