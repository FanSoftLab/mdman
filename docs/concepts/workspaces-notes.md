# Workspaces and Notes

## Purpose
Explain how mdman finds your **notes**.

## What It Is
A **workspace** is the root **folder** you open in mdman. A **note** is a text file in it or anywhere else on your disk. mdman has no database: the files are the only copy.

## Key Behaviors
- **One workspace**: Only one **workspace** is open at a time. It opens again at the next start.
- **Files shown**: `.md`, `.markdown`, `.mdown`, `.mkd`, `.mdx`, and `.txt`. Hidden files are not shown.
- **Order**: **Folders** first, then **notes**, each in alphabetical order.
- **Other programs**: When another program changes an open **note**, mdman loads it again. When the **note** has unsaved changes, mdman asks before it overwrites the file.

## Settings
| Setting | Key | Values |
|---|---|---|
| Workspace | `workspace` | Absolute path |

## Limitations
- A **note** outside the **workspace** is not in the tree. Open it with `Ctrl+O`.

## Related Topics
- [Open Your First Folder](../getting-started/open-first-folder.md)
- [Organize Folders and Files](../tasks/organize-folders-files.md)
