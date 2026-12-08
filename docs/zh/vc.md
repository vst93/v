# 多设备文本共享

[English](../en/vc.md) · [简体中文](vc.md) · [所有命令](../../README.zh-CN.md)

通过频道在多设备间共享文本。创建频道，分享链接/二维码/短码，即可在 CLI 和浏览器
之间实时交换文本。

```bash
# 创建新频道（默认）——显示链接、二维码和短码
$ v vc

# 创建并自动复制：收到的文本会复制到剪贴板
$ v vc -copy

# 用 4 位短码加入频道
$ v vc -join ab12

# 加入（提示输入短码）
$ v vc -join

# 使用自定义服务器
$ v vc -host https://my-server.com

# 管道模式：不进入交互会话，直接发送文本
$ echo "hello from CLI" | v vc -join ab12
```

## 参数

| 参数 | 说明 |
|------|------|
| `-new` | 创建随机频道（默认） |
| `-join` | 加入频道（可把短码作为参数） |
| `-copy` | 自动复制收到的文本到剪贴板 |
| `-host` | 自定义服务器地址（默认 `https://meimingzi.top`） |
| `-h` | 显示帮助 |

## 会话内命令

| 命令 | 操作 |
|------|------|
| `~help` | 显示可用命令 |
| `~refresh` | 立即拉取新消息 |
| `~code` | 再次显示短码 |
| `~url` | 再次显示链接和二维码 |
| `~quit` | 退出会话 |

二维码在终端原生渲染（无外部依赖）。自动复制使用系统剪贴板
（xclip/wl-clipboard/pbcopy）。输入空行或按 Ctrl-C 退出会话。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/vc.md)
