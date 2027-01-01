# mdman

[![Go Version](https://img.shields.io/github/go-mod/go-version/FanSoftLab/mdman)](https://go.dev/) [![License](https://img.shields.io/github/license/FanSoftLab/mdman)](./LICENSE) [![Go Report Card](https://goreportcard.com/badge/github.com/FanSoftLab/mdman)](https://goreportcard.com/report/github.com/FanSoftLab/mdman) [![Go Reference](https://pkg.go.dev/badge/github.com/FanSoftLab/mdman.svg)](https://pkg.go.dev/github.com/FanSoftLab/mdman)

**Privacy-first, local-only Markdown editor** for Linux, Windows, and macOS. The interface is native: [MyGo](https://github.com/egoist/mygo) draws it on the GPU, without a web view.

## Demo

![Editor and preview, dark](assets/screenshots/preview.webp)

![Table editor](assets/screenshots/table-editor.webp)

## Getting Started

### Install

Download a file from the [Releases page](https://github.com/FanSoftLab/mdman/releases): `.exe` for Windows, `.deb`, `.rpm`, or `.tar.gz` for Linux. For macOS, build from the source.

Linux needs **GTK 4.14** or later (Ubuntu 24.04, Debian 13). On an older system, build the Flatpak with `scripts/flatpak.sh`. See [Install and Run](docs/getting-started/install-and-run.md).

### Build from Source

Only Go 1.27 or later is necessary: no C compiler, Node.js, or Docker.

```bash
git clone https://github.com/FanSoftLab/mdman.git
cd mdman
go run . file.md                                # Run
./build.sh                                      # Files for this system in dist/
./build.sh -os linux,windows -arch amd64 -v 0.1.0
```

### Command Line

```bash
mdman file1.md file2.md    # Open files in tabs
mdman ~/notes              # Open a folder
```

## Features

### Writing
- **Editor, split, or preview**, with synchronized scrolling
- **Table editor**: type in a grid, add and move rows and columns, merge cells, set headers and alignment, paste from a spreadsheet
- **GitHub Flavored Markdown**: tables, task lists, alerts, footnotes, front matter, and a safe part of HTML
- **Tabs**, which open again after a restart
- **Toolbar, context menu, and shortcuts** that also remove the format they add
- **Find and replace**, also a search in the preview
- **Large documents**: only the blocks in view are laid out

### Diagrams and Math
- **Mermaid**: flowchart, sequence, class, state, ER, pie, Gantt, git graph, journey, mindmap, and more
- **TeX formulas**: `$...$` and `$$...$$`
- Both are drawn by Go libraries inside the program, without a network connection

### Files
- **Plain files** in your folders. There is no database
- **Explorer**, recent files, and a table of contents
- **Safe saving**: mdman asks before it overwrites a file that another program changed
- **Print** through the web browser, also to PDF

### Look and Language
- **Themes**: light, dark, or that of the system, separately for the preview
- **Languages**: English and Ukrainian
- **Auto-hide UI** for more space

### Privacy
- Nothing is uploaded. Only images in documents can come from the internet, and you can turn that off

## Documentation

- **Getting Started**
  - [Install and Run](docs/getting-started/install-and-run.md)
  - [Open Your First Folder](docs/getting-started/open-first-folder.md)
  - [Create Your First Note](docs/getting-started/create-first-note.md)
- **Tasks**
  - [Write and Format Markdown](docs/tasks/write-format-markdown.md)
  - [Use the Toolbar](docs/tasks/use-toolbar.md)
  - [Use Keyboard Shortcuts](docs/tasks/use-keyboard-shortcuts.md)
  - [Work with Tables](docs/tasks/work-with-tables.md)
  - [Use the Context Menu](docs/tasks/use-context-menu.md)
  - [Work with Diagrams](docs/tasks/work-with-diagrams.md)
  - [Work with Math](docs/tasks/work-with-math.md)
  - [Organize Folders and Files](docs/tasks/organize-folders-files.md)
  - [Configure Settings](docs/tasks/configure-settings.md)
- **Concepts**
  - [Workspaces and Notes](docs/concepts/workspaces-notes.md)
  - [Themes and Appearance](docs/concepts/themes-appearance.md)
  - [Auto-hide UI](docs/concepts/auto-hide-ui.md)
  - [Mermaid Diagrams](docs/concepts/mermaid-diagrams.md)
  - [TeX Math](docs/concepts/tex-math.md)
  - [mdman on Linux](docs/concepts/linux-gtk.md)
  - [Reproducible Builds](docs/concepts/reproducible-builds.md)
  - [Help Panel](docs/concepts/help-panel.md)
- **Reference**
  - [Keyboard Shortcuts](docs/reference/keyboard-shortcuts.md)
  - [Settings Reference](docs/reference/settings-reference.md)
  - [Markdown Syntax Supported](docs/reference/markdown-syntax.md)
  - [CLI and Build Reference](docs/reference/cli-build-reference.md)
- **Troubleshooting**
  - [App Won't Start on Linux](docs/troubleshooting/app-wont-start-linux.md)
  - [Files Not Saving](docs/troubleshooting/files-not-saving.md)
  - [Diagrams Not Rendering](docs/troubleshooting/diagrams-not-rendering.md)
  - [Math Not Rendering](docs/troubleshooting/math-not-rendering.md)
  - [Settings Not Persisting](docs/troubleshooting/settings-not-persisting.md)
  - [Build Failures](docs/troubleshooting/build-failures.md)
- **Appendix**
  - [Glossary](docs/appendix/glossary.md)
  - [Licenses](docs/appendix/licenses.md)
  - [Changelog](docs/appendix/changelog.md)

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for guidelines on:
- Reporting issues and suggesting features
- Pull request process
- Documentation standards (ISO/IEC/IEEE 26514 + ASD-STE100)
- Development setup and code style
- Testing and release process

## Contributors

Thanks to all contributors! See [GitHub contributors](https://github.com/FanSoftLab/mdman/graphs/contributors).

## License

mdman has the [MIT license](./LICENSE). Copyright © 2026 nikolya, © 2025 Fathan.

The main components and their licenses are in [LICENSES.md](./LICENSES.md) and in the app: Help → Licenses. The license texts of everything inside the binary are in [third_party/licenses.txt](./third_party/licenses.txt).
