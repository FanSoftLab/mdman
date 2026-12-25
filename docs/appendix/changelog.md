# Changelog

> **Canonical changelog:** [CHANGELOG.md](../../CHANGELOG.md) at repository root.
> This file mirrors the root changelog for documentation site integration.

## Format
Based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Categories: **Added**, **Changed**, **Fixed**, **Removed**, **Security**.

## Unreleased

## [1.1.1] - 2026-12-25
### Fixed
- Text selected in the editor no longer clears the selection in other programs on Linux (X11).

## [1.1.0] - 2026-12-23
### Security
- Sanitize rendered Markdown with DOMPurify. Before, HTML in an opened document could run scripts with access to the file API.
- Run Mermaid in `strict` mode and add a Content Security Policy to builds.
- Open links in the system browser. The app window never leaves the app.
- Print with bundled styles only. Nothing is downloaded from a CDN.
- `ResolveMediaURL` serves image files only. `DeletePath` refuses the workspace root. `RenamePath` does not replace an existing file.
- Pin the Go toolchain to 1.27.5 and update DOMPurify to fix known vulnerabilities.

### Added
- Ask before a tab or the window closes with unsaved changes, and before a save replaces a file changed by another program.
- An open file reloads when another program changes it.
- Links to other Markdown files open in a tab.
- `mdman -version`.
- Full license texts of all components in **Help** → **Licenses**. `./build.sh licenses` collects them.
- The Linux AppImage contains the license files of all bundled Debian libraries and links to their source code.

### Changed
- Formatting buttons that do not fit in the toolbar move to the **More options** menu.
- In a narrow window, one side panel opens over the preview.
- `Ctrl+H` opens find and replace everywhere. `F1` opens **Help**, `Shift+F1` the Markdown shortcuts of the editor.
- Pane borders are easier to grab and move with the arrow keys.
- Diagram menu icons are monochrome and match the diagram type.
- The Markdown web worker now runs. Before, it always failed and rendering blocked the interface.
- An edit rebuilds only the changed blocks. Mermaid is loaded on first use.

### Fixed
- `Ctrl+W` closes the tab. `Esc` closes **Help** and the side panels.
- Line numbers in the dark theme have enough contrast.
- The context menu of the editor uses the selected language.
- Unsaved edits are kept when you switch tabs. Each tab has its own undo history.
- A save during a tab switch no longer writes one file into another. An unreadable file is no longer replaced with an empty one.
- Files are written atomically. CRLF line endings are kept. Files that are not UTF-8 are refused instead of damaged.
- Relative paths on the command line are resolved from the current directory.
- Shortcuts work with non-Latin keyboard layouts.
- Table of contents, find and replace, local images after an edit, image names with spaces, and reference links.
- The recent files limit is no longer reset when the theme changes.

## [1.0.0] - 2026-01-15
### Added
- Rename application to **mdman** (from mdmark).
- Persist pane layout state (`sidebarWidth`, `editorWidthPercent`, `tocWidth`, `showDesktopSidebar`) in `localStorage` with `settings.json` fallback.
- Startup theme flash fix: window background matches saved theme before frontend loads.
- **LICENSES.md** with full third-party attribution.
- Ukrainian (`uk`) localization for all UI strings.
- **Settings** panel: App theme, Preview theme, Language, Recent files limit.
- **Help** panel: Overview, Shortcuts, About, Licenses tabs with search.
- **Recent Files** panel with clear action.
- **Table of Contents** (TOC) panel with heading sync.
- **Find & Replace** dialog with case-sensitive, whole-word, regex options.
- **Print** dialog with light-theme rendering for diagrams and math.
- **Auto-hide UI** mode (hides sidebar/toolbar until pointer nears edge).
- **View-only mode** (preview only, no editor).
- **Word Wrap** toggle.
- **Sync Scroll** toggle (section-based mapping).
- Keyboard shortcuts for all major actions.
- Context menu in editor with formatting, headings, blocks, extras.
- Toolbar with formatting, diagram, math, view toggles.
- Tabbed interface (new, close, switch, dirty indicator).
- Drag-and-drop folder/file organization in sidebar.
- File operations: New File, New Folder, Rename, Delete, Download as Markdown.
- Open Folder / Open File / Save / Save As.
- Backup/Import (JSON) for full workspace migration.
- Mermaid diagrams (flowchart, sequence, class, state, pie, gantt, gitgraph, ER, journey).
- KaTeX math (inline `$...$`, block `$$...$$`).
- GitHub Flavored Markdown (GFM): tables, task lists, strikethrough, autolinks.
- Syntax highlighting (highlight.js) for code blocks.
- Dark/light/system themes for app and preview independently.
- Window state persistence (position, size, maximized).
- Single-instance lock with second-instance file opening.
- CLI file arguments: `mdman file1.md file2.md`.
- Cross-platform build via Docker (`build.sh`): Linux, Windows, macOS, AMD64, ARM64.
- Linux AppImage with bundled WebKitGTK helpers.
- Reproducible builds with version, time, commit, source embedding.

### Fixed
- AppImage black screen on Linux (bundled WebKitGTK helpers, `WebviewGpuPolicyOnDemand`).
- Startup theme flash (window background set before show).
- Settings persistence across restarts (dual `localStorage`/`settings.json`).
- Window restore on Wayland/NVIDIA (delayed `WindowShow`).
- Memory leaks in scroll sync (RAF cleanup, debounce).

## [0.9.0] - 2025-12-20
### Added
- Initial Markdown editor with CodeMirror 6.
- Live preview with GitHub Markdown CSS.
- Basic toolbar (bold, italic, headings, lists, code).
- Sidebar file tree.
- Dark theme only.

### Fixed
- Basic rendering and editing.

## [0.1.0] - 2025-11-01
### Added
- Project initialization.
- Wails v2 + Svelte 5 scaffold.
- Basic Go backend with file operations.

---

## Version Numbering
- **Major**: Breaking changes to data format, CLI, or plugin API.
- **Minor**: New features, UI additions, new settings.
- **Patch**: Bug fixes, performance, minor corrections.

## Release Process
1. Commit everything and set `GITHUB_TOKEN`.
2. Run `scripts/release.sh 1.2.0`: it builds, tags and publishes the GitHub release.

## Related Topics
- [CLI and Build Reference](../reference/cli-build-reference.md)
- [Install and Run](../getting-started/install-and-run.md)