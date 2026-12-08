# 文本保存为文件

[English](../en/save2file.md) · [简体中文](save2file.md) · [所有命令](../../README.zh-CN.md)

把文本写入新的文本文件。输入默认来自剪贴板，也可用管道或位置参数；输出默认保存到
`~/Downloads`，文件名为秒级时间戳。保存后，在平台支持时会用文件管理器定位到该文件。
短命令 `s2f`。

```bash
# 把剪贴板文本保存到 ~/Downloads/<timestamp>.txt
$ v save2file

# 保存管道文本
$ echo "hello" | v save2file

# 保存参数文本
$ v save2file "hello world"

# 自定义文件名和目录
$ v save2file -name notes.txt -dir ~/notes

# 完整自定义路径
$ v save2file -out /tmp/note.txt
```

## 参数

| 参数 | 说明 |
|------|------|
| `-name <file>` | 文件名 |
| `-dir <path>` | 保存目录（默认 `~/Downloads`） |
| `-out <path>` | 完整输出路径 |
| `-no-reveal` | 保存后不定位文件 |
| `-pipe` | 从管道/stdin 读取（自动检测） |
| `-h` | 显示帮助 |

定位行为：macOS 用 `open -R`，Windows 用资源管理器的选中，Linux 用 FileManager1
（`dbus`）或 `xdg-open`。用 `-no-reveal` 跳过。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/save2file.md)
