# Open Your First Folder

## Goal
Open a **workspace** (root folder) in the **sidebar** to browse and edit **notes**.

## Prerequisites
- mdman is running (see [Install and Run](install-and-run.md)).
- The folder exists on your disk.

## Procedure
1. Click **Open folder** in the **sidebar**.
2. In the system dialog, select the folder.
3. Click a **folder** in the tree to expand it. Click a **note** to open it in a **tab**.

You can also drop a folder on the window, or start mdman with it: `mdman ~/notes`.

## Expected Result
- The **sidebar** shows the folders and Markdown files of the **workspace**.
- Hidden files and folders (names that start with `.`) are not shown.
- The same **workspace** opens at the next start.

## Recovery / Common Errors

| Error / Situation | Cause | Corrective Action |
|---|---|---|
| "Could not read the folder" | No permission to read it | Select a folder you can read |
| "No Markdown files in this folder" | The folder has no Markdown files or subfolders | Save a **note** there (see [Create Your First Note](create-first-note.md)) |
| New files are not in the tree | Another program added them | Click **Refresh** in the **sidebar** |

## Limitations
- Only one **workspace** can be open at a time.

## Related Topics
- [Create Your First Note](create-first-note.md)
- [Organize Folders and Files](../tasks/organize-folders-files.md)
- [Concept: Workspaces and Notes](../concepts/workspaces-notes.md)
