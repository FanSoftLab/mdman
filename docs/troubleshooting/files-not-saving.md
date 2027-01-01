# Files Not Saving / Permission Errors

## Symptom
mdman shows "Could not save the file".

## Verified Cause(s)

| Cause | Evidence |
|---|---|
| No permission to write to the file, or in the folder of a new file | `permission denied` in the message |
| The disk is full | `no space left on device` in the message |
| The file is open in another **tab** | "this file is open in another tab" |

mdman writes a new file next to the old one and then replaces the old one. Thus a full disk does not damage the old file. When the folder is read-only but the file is not, mdman writes into the file itself.

## Corrective Actions
1. Read the message: it has the reason.
2. Press `Ctrl+Shift+S` and save to a folder that you can write to. The text in the **tab** is not lost.
3. Correct the permissions of the folder, or free some space.

## Another Program Changed the File
mdman asks before it overwrites such a file. Select **Cancel** to keep the version on the disk, and **Save as…** to keep both.

## Related Topics
- [Create Your First Note](../getting-started/create-first-note.md)
- [Organize Folders and Files](../tasks/organize-folders-files.md)
