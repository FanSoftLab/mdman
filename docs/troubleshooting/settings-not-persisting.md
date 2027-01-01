# Settings Not Persisting

## Symptom
Settings return to old values after a restart, or mdman shows "Could not save the settings".

## Verified Cause(s)

| Cause | Evidence |
|---|---|
| mdman cannot write to its folder | The message shows after each change |
| `settings.json` is not valid JSON | All settings are the defaults after the start |
| The Flatpak and the normal program have different folders | The settings differ between the two |

## Corrective Actions
1. Find the folder in the [Settings Reference](../reference/settings-reference.md).
2. Check that it belongs to you: `ls -ld ~/.config/mdman`.
3. Close mdman before you edit `settings.json` by hand.
4. To start with the defaults, close mdman and rename `settings.json`.

## Related Topics
- [Configure Settings](../tasks/configure-settings.md)
- [Settings Reference](../reference/settings-reference.md)
