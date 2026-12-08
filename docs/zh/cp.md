# 复制到剪贴板

[English](../en/cp.md) · [简体中文](cp.md) · [所有命令](../../README.zh-CN.md)

把文本复制到剪贴板，专为管道模式设计，方便与其他命令串联。

```bash
# 把管道输入复制到剪贴板
$ echo "Hello World" | v cp

# 直接复制参数
$ v cp "some text"

# 复制前去除首尾空白
$ printf '  \n  Hello  \n  ' | v cp -trim
# 复制的是 "Hello"

# 只去除一侧
$ echo "  hello  " | v cp -triml   # 复制 "hello  "
$ echo "  hello  " | v cp -trimr   # 复制 "  hello"
```

## 参数

| 参数 | 说明 |
|------|------|
| `-trim` | 去除首尾空白（空格、制表符、换行） |
| `-triml` | 只去除开头空白 |
| `-trimr` | 只去除结尾空白 |
| `-pipe` | 从管道/stdin 读取（自动检测） |
| `-h` | 显示帮助 |

输入优先级：管道 > 参数 > 剪贴板。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/cp.md)
