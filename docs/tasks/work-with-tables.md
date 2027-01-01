# Work with Tables

## Goal
Make a table, or change one that is in the text, in the **table editor**.

## Prerequisites
- A Markdown file is open, and its text shows (**Editor** or **Split**).

![Table editor](../../assets/screenshots/table-editor.webp)

## Procedure

### Open the Table Editor
1. For a new table, put the cursor where the table goes. To change a table, put the cursor in it.
2. Click **Table** on the **toolbar**. For a table in the text, you can also right-click it and select **Edit table**.
3. Change the table. Then click **Insert** or **Apply**.

One `Ctrl+Z` in the document takes the whole change back.

### Write in the Cells
Click a cell and type. Markdown works in cells, for example `**bold**`.

| Key | Action |
|-----|--------|
| `Tab`, `Shift+Tab` | Next or previous cell. `Tab` in the last cell adds a row |
| `Enter` | Cell below |
| `Shift+Enter` | New line in the cell |
| Arrows | Go to the next cell at the edge of the text |
| `Shift` + arrows | Select cells |
| `Ctrl+B`, `Ctrl+I` | Bold, italic |
| `Ctrl+Z`, `Ctrl+Shift+Z` | Undo, redo |
| `Ctrl+Enter` | **Insert** or **Apply** |

`Esc` or a click outside closes the window. When there are changes, mdman asks first. **Cancel** closes it without a question.

You can paste cells from a spreadsheet. The table grows when it needs to.

### Add, Move, and Delete Rows and Columns
- Click **+** at the right or at the bottom to add a column or a row at the end.
- Use the **Row** and **Column** menus to insert, move, clear, or delete. The same menus open with a right-click on a cell, a row number, or a column letter.
- Click a row number or a column letter to select the whole row or column.

### Merge Cells
1. Drag across the cells, or click the first one and then the last one with `Shift`.
2. Click **Merge**. The texts go into one cell, each on a line.
3. To take a merged cell apart, select it and click **Split**.

### Delete the Table
Click **Delete table** at the bottom left. This button shows only for a table that is in the text.

### Set Headers and Alignment
- **Header row** and **Header column** make the first row or column headers.
- The alignment buttons align the whole column. Click the same button again to remove the alignment.

## Expected Result
mdman writes the table as Markdown when it can. Markdown has no merged cells, no header columns, and no tables without a header row. mdman writes those tables as HTML, and the editor tells you so. The **preview**, GitHub, and most other programs show both.

## Recovery / Common Errors

| Error / Situation | Cause | Corrective Action |
|---|---|---|
| "This table is too big or too complex to edit here…" | The table has over 1500 cells, or HTML that the editor would lose | Change the text of the table |
| An empty table opens, not the one in the text | The cursor is not in the table | Click **Cancel**, and put the cursor in the table |
| **Merge** is gray | Only one cell is selected | Drag across several cells |
| The table is HTML after **Apply** | It has merged cells or a header column, or no header row | Split the cells, turn **Header column** off and **Header row** on |

## Limitations
- The **table editor** opens from the text, not from the **preview**.
- A table can have up to 1500 cells.
- The **table editor** does not open HTML tables with parts that it would lose, for example a caption, a table in a table, or row styles. Change the text of such a table.

## Related Topics
- [Use the Toolbar](use-toolbar.md)
- [Use the Context Menu](use-context-menu.md)
- [Reference: Keyboard Shortcuts](../reference/keyboard-shortcuts.md)
- [Reference: Markdown Syntax Supported](../reference/markdown-syntax.md)
