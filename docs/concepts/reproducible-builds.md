# Reproducible Builds

## Purpose
Explain how `build.sh` makes the release files.

## What It Is
mdman is written in Go without cgo. Thus one computer with Go can build the files for Linux, Windows, and macOS. Docker, Node.js, and a C compiler are not necessary.

## Key Behaviors
- **Dependencies**: `go.mod` and `go.sum` fix the version and the checksum of each module, also of the build tool `mygo`.
- **Packages**: `mygo build` makes the `.deb`, `.rpm`, and `.tar.gz` packages, and gives the Windows program its icon.
- **Checksums**: `dist/checksums.sha256` has the SHA-256 of each file.

## Version Embedding
| Variable | Value |
|---|---|
| `main.version` | `-v`, or the git tag, or `dev-<short-SHA>` |
| `main.buildTime` | UTC time, ISO 8601 |
| `main.buildCommit` | Full SHA of the commit |
| `main.buildSource` | Address of the git remote, or `local` |

To see them, run `mdman -version`.

## Limitations
- Two builds differ in the time of the build. They are not the same bit for bit.
- The files are not signed.

## Related Topics
- [CLI and Build Reference](../reference/cli-build-reference.md)
- [Install and Run](../getting-started/install-and-run.md)
