# Changelog

> **Canonical changelog:** [CHANGELOG.md](../../CHANGELOG.md) at repository root.
> This file mirrors the root changelog for documentation site integration.

## Format
Based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Categories: **Added**, **Changed**, **Fixed**, **Removed**, **Security**.

## [0.1.0] - 2027-01-01
The first release of mdman, a Markdown editor for Linux, Windows, and macOS. The interface is native: [MyGo](https://github.com/egoist/mygo) draws it on the GPU, without a web view.

### Added

#### Writing
- Three views: **Editor**, **Split**, and **Preview**, with synchronized scrolling.
- Toolbar, context menu, and shortcuts for text, headings, lists, links, images, code, quotes, formulas, and diagrams. The same command removes the format.
- Table editor: type in a grid, add, move, and delete rows and columns, merge and split cells, align columns, and set a header row and a header column. It makes new tables and edits those in the text, Markdown or HTML.
- List of Markdown elements with `Ctrl+Space`, and edits in several places with `Ctrl+D`.
- Find and replace in the text, and a search in the preview.

#### Preview
- GitHub Flavored Markdown: tables, task lists, alerts, footnotes, front matter, and a safe part of HTML.
- TeX formulas and Mermaid diagrams, drawn inside the program without a network connection. A click enlarges a diagram.
- Large documents: only the blocks in view are laid out, and only what shows is parsed.

#### Files
- Tabs, which open again after a restart. A new tab shows links to open a file, a folder, or a recent file.
- Explorer of a folder, recent files, and a table of contents.
- mdman asks before it closes unsaved text, and before it overwrites a file that another program changed. Open files follow changes on the disk.
- Print through the web browser, also to PDF.

#### Window
- Light and dark theme, or that of the system, separately for the preview.
- English and Ukrainian.
- Auto-hide mode, word wrap, and a layout for narrow windows.
- Help with a search on all pages, shortcuts, examples of Markdown, and license texts.

#### Packages
- Linux: a program, `.deb`, `.rpm`, and `.tar.gz`. `scripts/flatpak.sh` builds a Flatpak for systems with an older GTK.
- Windows: `.exe`.

### Security
- Nothing is uploaded. Images from the internet can be turned off.
- Documents cannot run scripts, reach addresses of the local network, or open files on network shares.

### Known Limitations
- Linux needs GTK 4.14 or later (Ubuntu 24.04, Debian 13), or the Flatpak.
- The files are not signed. Windows can show a warning at the first start.
- There is no file for macOS yet: build it from the source.

---

## Version Numbering
- **Major**: Changes that break files, settings, or the command line.
- **Minor**: New features and settings.
- **Patch**: Corrections only.

## Release Process
1. Add the section of the version to this file and commit everything.
2. Run `scripts/release.sh X.Y.Z` with `GITHUB_TOKEN` set. It builds, tags, and publishes the GitHub release with the text of the section.

## Related Topics
- [CLI and Build Reference](../reference/cli-build-reference.md)
- [Install and Run](../getting-started/install-and-run.md)
