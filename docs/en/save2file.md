# Save Text to File

[English](save2file.md) · [简体中文](../zh/save2file.md) · [All commands](../../README.md)

Write text to a new text file. Input defaults to the clipboard and falls back
through pipe and positional arguments; output defaults to `~/Downloads` with a
second-level timestamp filename. After saving, the file manager reveals the
file when the platform supports it. `s2f` is the short form.

```bash
# Save the clipboard text to ~/Downloads/<timestamp>.txt
$ v save2file

# Save piped text
$ echo "hello" | v save2file

# Save text passed as an argument
$ v save2file "hello world"

# Custom filename and directory
$ v save2file -name notes.txt -dir ~/notes

# Full custom path
$ v save2file -out /tmp/note.txt
```

Reveal behavior: `open -R` on macOS, Explorer's select on Windows, and
FileManager1 (`dbus`) or `xdg-open` on Linux. Use `-no-reveal` to skip it.

---

[← All commands](../../README.md) · [简体中文](../zh/save2file.md)
