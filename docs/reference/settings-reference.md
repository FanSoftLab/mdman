# Settings Reference

## Scope
All settings of mdman. Source: `settings.go`. Changes apply at once and go to `settings.json` after half a second.

## Settings Panel

| UI Label | Key | Values | Default | Description |
|---|---|---|---|---|
| App theme | `themeApp` | `system`, `light`, `dark` | `system` | Colors of the window and the **editor**. |
| Preview theme | `themePreview` | `system`, `light`, `dark` | `system` | Colors of the **preview**. `system` is the same as the app. |
| Language | `locale` | `en`, `uk`, or no key | no key | Without the key, mdman uses the language of the system. |
| Recent files to keep | `recentFileMax` | 1–1000 | 20 | Length of the list of **recent files**. |
| Word wrap | `wordWrap` | `true`, `false` | `true` | Wraps long lines in the **editor**. |
| Synchronized scrolling | `syncScroll` | `true`, `false` | `true` | Scrolls the **editor** and the **preview** together. |
| Hide the panels automatically | `autoHideUI` | `true`, `false` | `false` | See [Auto-hide UI](../concepts/auto-hide-ui.md). |
| Show TeX formulas | `math` | `true`, `false` | `true` | Without it, formulas show as text. |
| Show Mermaid diagrams | `mermaid` | `true`, `false` | `true` | Without it, diagrams show as code. |
| Load images from the internet | `remoteImages` | `true`, `false` | `true` | Without it, documents contact no servers. |

The button **Reset layout** puts the panels and their widths back to the defaults.

## Layout

| Key | Values | Default | Description |
|---|---|---|---|
| `viewMode` | `editor`, `split`, `preview` | `split` | What the window shows. |
| `viewOnlyMode` | `true`, `false` | `false` | `true` when `viewMode` is `preview`. |
| `showDesktopSidebar` | `true`, `false` | `true` | The **sidebar**. |
| `showTOC` | `true`, `false` | `false` | The **table of contents**. |
| `sidebarWidth` | 150–500 | 250 | Width of the **sidebar**. |
| `editorWidthPercent` | 20–80 | 50 | Share of the **editor**. |
| `tocWidth` | 150–600 | 280 | Width of the panel on the right. |
| `workspace` | Absolute path | empty | The **workspace**. |
| `session` | `tabs`, `activeTabId` | empty | The open **tabs**: paths and titles only, no text. |

## Files

| File | Contents |
|---|---|
| `settings.json` | All settings above |
| `recent.json` | The **recent files** |
| `window-state.json` | Size and position of the window |

| System | Folder |
|---|---|
| Linux | `$XDG_CONFIG_HOME/mdman`, usually `~/.config/mdman` |
| Flatpak | `~/.var/app/com.fansoftlab.mdman/config/mdman` |
| macOS | `~/Library/Application Support/mdman` |
| Windows | `%APPDATA%\mdman` |

mdman keeps keys that it does not know.

## Related Topics
- [Configure Settings](../tasks/configure-settings.md)
- [Troubleshooting: Settings Not Persisting](../troubleshooting/settings-not-persisting.md)
