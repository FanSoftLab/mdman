# CLI and Build Reference

## Scope
The command line of mdman, `build.sh`, and the scripts of the repository. Source: `main.go`, `build.sh`, `scripts/`, `mygo.json`.

## mdman

```bash
mdman [-version] [file.md | folder ...]
```

| Argument | Description |
|---|---|
| `file.md` | Opens the file in a **tab**. Several files are possible. |
| `folder` | Opens the folder as the **workspace**. |
| `-version` | Prints the version, commit, time, and source of the build. |

Only one mdman runs at a time. A second start gives its files to the open window and brings that window to the front.

## build.sh

| Flag | Values | Default | Description |
|---|---|---|---|
| `-mode` | `release`, `debug` | `release` | `debug` keeps the debug information. |
| `-os` | `linux`, `windows`, `darwin`, `all` (comma-separated) | This system | Target systems. |
| `-arch` | `amd64`, `arm64`, `all` (comma-separated) | This computer | Target architectures. |
| `-run-tests` | — | off | Runs `go vet` and `go test` first. A failure stops the build. |
| `-v`, `--version` | For example `0.1.0` | Git tag or `dev-<short-SHA>` | Version in the program and its packages. |
| `-o` | Folder | `dist` | Where the files go. |

### Output

| System | Files |
|---|---|
| Linux | `mdman-linux-<arch>`, and the same name with `.deb`, `.rpm`, `.tar.gz` |
| Windows | `mdman-windows-<arch>.exe` |
| macOS | `mdman-darwin-<arch>.tar.gz` with `mdman.app` |
| All | `checksums.sha256` |

### Examples
```bash
./build.sh
./build.sh -os linux,windows -arch amd64 -v 0.1.0
./build.sh -run-tests
```

## Scripts

| Script | Description |
|---|---|
| `scripts/flatpak.sh` | Builds a Flatpak and installs it for the current user. `NO_INSTALL=1` only builds. `RUNTIME=50` uses another GNOME runtime. |
| `scripts/licenses.sh` | Writes the license texts to `third_party/licenses.txt`. Run it after a change in `go.mod`. |
| `scripts/release.sh X.Y.Z` | Builds, tags, and publishes a release, with the section of the version from `CHANGELOG.md`. `--snapshot` only builds. |

## MyGo Tools

```bash
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.19 generate   # after a change in locales/*.json
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.19 vet .
```

`mygo.json` has the name, the identifier, the file types, and the Linux packages of the app.

## Related Topics
- [Install and Run](../getting-started/install-and-run.md)
- [Troubleshooting: Build Failures](../troubleshooting/build-failures.md)
- [Concept: Reproducible Builds](../concepts/reproducible-builds.md)
