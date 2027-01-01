# Themes and Appearance

## Purpose
Set the colors of mdman.

## What It Is
The **app theme** colors the window, the **sidebar**, the **toolbar**, and the **editor**. The **preview theme** colors the **preview** only. The colors are those of GitHub, light and dark.

## Key Behaviors
- **System**: The app follows the light or dark mode of the system, also while it runs.
- **Same as the app**: The **preview** has the theme of the window. This is the default.
- **Diagrams and formulas**: Follow the **preview theme**.
- **Print**: Always light.

## Settings
| Setting | Key | Values | Default |
|---|---|---|---|
| App theme | `themeApp` | `dark`, `light`, `system` | `system` |
| Preview theme | `themePreview` | `dark`, `light`, `system` | `system` |

For `themePreview`, `system` means "same as the app".

## Limitations
- You cannot make themes of your own.

## Related Topics
- [Configure Settings](../tasks/configure-settings.md)
- [Reference: Settings Reference](../reference/settings-reference.md)
