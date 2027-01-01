# Keyboard Shortcuts Reference

## Scope
The keyboard shortcuts of mdman. Source: `app.go` (`shortcuts`), `toolbar.go` (tools), `complete.go` (editor), and `table_view.go` (table editor). On macOS, use `Cmd` for `Ctrl` and `Option` for `Alt`. Shortcuts work on a Cyrillic keyboard layout by the place of the key.

## Files and Windows

| Shortcut | Action |
|---|---|
| `Ctrl+S` | Save |
| `Ctrl+Shift+S` | Save as |
| `Ctrl+O` | Open file |
| `Ctrl+T`, `Ctrl+N` | New **tab** |
| `Ctrl+W` | Close **tab** |
| `Ctrl+Tab`, `Ctrl+Shift+Tab` | Next and previous **tab** |
| `Ctrl+P` | Print |
| `F1` | Help |
| `Shift+F1` | Help, page **Shortcuts** |
| `Esc` | Close the find bar, the help, or the panel on the right |

## Formatting

| Shortcut | Action | Markdown Syntax |
|---|---|---|
| `Ctrl+B` | Bold | `**text**` |
| `Ctrl+I` | Italic | `_text_` |
| `Ctrl+Shift+~` | Strikethrough | `~~text~~` |
| ``Ctrl+` `` | Inline code. Several lines: code block | `` `text` `` |
| `Ctrl+K` | Link | `[text](url)` |

## Lines

| Shortcut | Action | Markdown Syntax |
|---|---|---|
| `Ctrl+Alt+1` to `Ctrl+Alt+6` | Heading 1 to 6 | `#` to `######` |
| `Ctrl+.` | Bullet list | `-` |
| `Ctrl+Shift+.` | Numbered list | `1.` |
| `Ctrl+Q` | Quote | `>` |

Press the shortcut again to remove the format.

## Editing

| Shortcut | Action |
|---|---|
| `Ctrl+F` | Find, in the **editor** or in the **preview** |
| `Ctrl+H` | Find and replace |
| `F3`, `Shift+F3` | Next and previous match |
| `Ctrl+D` | Select the next occurrence |
| `Ctrl+Shift+L` | Select all occurrences |
| `Ctrl+Space` | List of Markdown elements to insert |
| `Ctrl+Z` | Undo |
| `Ctrl+Shift+Z`, `Ctrl+Y` | Redo |
| `Ctrl+A`, `Ctrl+X`, `Ctrl+C`, `Ctrl+V` | Select all, cut, copy, paste |

## Table Editor

| Shortcut | Action |
|---|---|
| `Tab`, `Shift+Tab` | Next and previous cell. `Tab` in the last cell adds a row |
| `Enter` | Cell below |
| `Shift+Enter` | New line in the cell |
| Arrows | At the edge of the text: the next cell in that direction |
| `Shift` + arrows | At the edge of the text: select cells |
| `Delete`, `Backspace` | Clear the selected cells, when there are several |
| `Ctrl+C`, `Ctrl+X` | Copy or cut the selected cells for a spreadsheet, when there are several |
| `Ctrl+V` | Paste text, or cells from a spreadsheet |
| `Ctrl+B`, `Ctrl+I` | Bold, italic |
| `Ctrl+Z` | Undo |
| `Ctrl+Shift+Z`, `Ctrl+Y` | Redo |
| `Ctrl+Enter` | **Insert** or **Apply** |
| `Esc` | End the selection of several cells. Then close the **table editor** |

## Related Topics
- [Use Keyboard Shortcuts](../tasks/use-keyboard-shortcuts.md)
- [Use the Toolbar](../tasks/use-toolbar.md)
- [Work with Tables](../tasks/work-with-tables.md)
