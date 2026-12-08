# JSON 转 Excel

[English](../en/json2excel.md) · [简体中文](json2excel.md) · [所有命令](../../README.zh-CN.md)

把 JSON 数据转换为 Excel（`.xlsx`）文件，支持嵌套对象和按键钻取。别名 `j2e`。

```bash
# JSON 文件转 Excel
$ v json2excel -file 'data/input.json' -k 'data.list'

# 直接传 JSON 字符串
$ v json2excel '[{"name":"张三","age":25},{"name":"李四","age":30}]'

# 管道输入
$ curl -s 'https://api.example.com/data' | v json2excel -k 'items'

# 指定输出路径
$ v json2excel -file 'data.json' -out '/custom/path/output.xlsx'

# 保留嵌套 JSON 为字符串（不展开列）
$ v json2excel -file 'data.json' -unexpand
```

## 参数

| 参数 | 说明 |
|------|------|
| `-file <path>` | 输入 JSON 文件路径 |
| `-out <path>` | 输出文件路径（默认 `~/Downloads`） |
| `-k` | 钻取键，用点号分隔（如 `-k data.list.items`） |
| `-unexpand` | 不把嵌套 JSON 对象展开为多列 |
| `-pipe` | 从 stdin/管道读取 JSON（自动检测） |
| `-h` | 显示帮助 |

内联 JSON 通过位置参数传入。输入优先级：管道 > `-file` > 位置参数。

---

[← 所有命令](../../README.zh-CN.md) · [English](../en/json2excel.md)
