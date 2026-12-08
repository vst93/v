# Text Translator

[English](tr.md) · [简体中文](../zh/tr.md) · [All commands](../../README.md)

Translate between Chinese and English using Youdao, Google Translate and CNKI (requires
internet). Text containing Chinese defaults to English; other text defaults to
Chinese. Use `-to en` or `-to zh` to choose the translation target for mixed-language
text. Youdao first looks up Chinese-English or English-Chinese entries, including
phrases, definitions and pronunciation. If a phrase is not in its dictionary,
Youdao's separate translation endpoint translates it to the selected language.

```bash
# English → Chinese
$ v tr 'Hello World'

# Chinese → English
$ v tr '你好世界'

# Choose the target language
$ v tr -to zh 'Go is fast，适合 CLI'

# Translate piped text; print only the translation
$ echo '你好世界' | v tr -raw
Hello World

# Read the clipboard and copy the translation back
$ v tr -clip -copy

# Enable/disable translation engines (saved in ~/.v_tools/settings.ini)
$ v tr -enable-google
$ v tr -disable-google
$ v tr -enable-cnki
$ v tr -disable-cnki
```

| Option | Description |
|--------|-------------|
| `-to en\|zh` | Target for Google, CNKI and Youdao translation; dictionary lookup auto-detects |
| `-clip` | Read input from the clipboard |
| `-raw` | Print only the first successful result to arrive, without colors |
| `-copy` | Copy the first successful translation to the clipboard |
| `-h` | Show help (also `-help` / `--help`) |

Input priority: pipe > positional text > `-clip`. Youdao starts first, with CNKI
and Google running concurrently. Terminal output always displays **Youdao → CNKI →
Google**: each enabled engine has its own loading animation, replaced in place as
soon as its result arrives. The colored headings, numbered definitions and brief
errors remain. Redirected output prints the complete results once in that order,
without loading animations. Long results are shown in full when loading finishes.
`-raw` and `-copy` use the first successful result to arrive, including Youdao
translations or definitions. A failed engine does not discard another engine's
successful result. Youdao automatically falls back to translation when its
dictionary has no entry, keeping the same loading indicator and result position.
Request failures use short messages without network details.

---

[← All commands](../../README.md) · [简体中文](../zh/tr.md)
