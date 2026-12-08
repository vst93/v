# JSON to Excel Converter

[English](json2excel.md) · [简体中文](../zh/json2excel.md) · [All commands](../../README.md)

Convert JSON data to Excel (.xlsx) files with support for nested objects and key drilling.

```bash
# Convert JSON file to Excel
$ v json2excel -file 'data/input.json' -k 'data.list'

# Convert JSON string directly
$ v json2excel '[{"name":"张三","age":25},{"name":"李四","age":30}]'

# Use pipe input
$ curl -s 'https://api.example.com/data' | v json2excel -k 'items'

# Specify output path
$ v json2excel -file 'data.json' -out '/custom/path/output.xlsx'

# Keep nested JSON as strings (don't expand columns)
$ v json2excel -file 'data.json' -unexpand
```

**json2excel options:**

| Option | Description |
|--------|-------------|
| `-file <path>` | Input JSON file path |
| `-out <path>` | Output file path (defaults to ~/Downloads) |
| `-k` | Drill down key, use dot separator (e.g., `-k data.list.items`) |
| `-unexpand` | Don't expand nested JSON objects to multiple columns |
| `-pipe` | Read JSON from stdin/pipe (auto-detected) |
| `-h` | Show help |

Inline JSON is passed as a positional argument. Input priority: pipe > `-file` > argument.

---

[← All commands](../../README.md) · [简体中文](../zh/json2excel.md)
