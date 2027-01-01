# Markdown Syntax Supported

## Scope
The Markdown that the **preview** of mdman shows. It is GitHub Flavored Markdown (GFM) with formulas and diagrams. The parser is that of MyGo (`ui/markdown/parser`).

## Text and Blocks

| Feature | Syntax |
|---|---|
| Headings | `#` to `######` |
| Bold, italic | `**text**`, `_text_` |
| Strikethrough | `~~text~~` |
| Inline code | `` `code` `` |
| Code block | ```` ```go ```` ... ```` ``` ```` |
| Quote | `> text` |
| Alerts of GitHub | `> [!NOTE]`, `> [!WARNING]` |
| Horizontal rule | `---` |
| Links and images | `[text](url)`, `![alt](url)` |
| Autolinks | `https://example.com` |
| Tables | `\| A \| B \|`, with `:---:` for alignment. See [Work with Tables](../tasks/work-with-tables.md) |
| Task lists | `- [ ]`, `- [x]` |
| Footnotes | `[^1]` and `[^1]: text` |
| Front matter | YAML between `---` at the start of the file |

## Formulas and Diagrams
- `$E = mc^2$` in a line, `$$...$$` or `\[...\]` on lines of their own. See [TeX Math](../concepts/tex-math.md).
- A code block with the tag `mermaid`. See [Mermaid Diagrams](../concepts/mermaid-diagrams.md).

## HTML
mdman draws a safe part of HTML itself: for example `<details>`, `<div align="center">`, `<img width="...">`, `<kbd>`, `<br>`, `<sub>`, `<sup>`, and tables, also with merged cells (`colspan`, `rowspan`). Scripts, styles, frames, and forms do not run.

## Links
- A link to a Markdown file opens it in a **tab**.
- A link to a heading (`#heading`) scrolls to it.
- A web link opens in the system browser.
- Files on network shares do not open from a document.

## Images
- Local images: the address starts from the folder of the **note**.
- Images from the internet: see **Load images from the internet** in the [settings](settings-reference.md).

## Related Topics
- [Write and Format Markdown](../tasks/write-format-markdown.md)
- [Work with Tables](../tasks/work-with-tables.md)
- [Work with Diagrams](../tasks/work-with-diagrams.md)
- [Work with Math](../tasks/work-with-math.md)
