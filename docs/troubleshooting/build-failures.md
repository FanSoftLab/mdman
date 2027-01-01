# Build Failures

## Symptom
`go build`, `./build.sh`, or `scripts/flatpak.sh` stops with an error.

## Verified Cause(s)

| Cause | Evidence | Action |
|---|---|---|
| Go is older than `go.mod` says | `go.mod requires go >= 1.27` | 1 |
| No network for the modules | `dial tcp` or `proxy.golang.org` in the output | 2 |
| The catalogs changed without their Go code | `undefined: locales.…` | 3 |
| The license texts are old | `TestLicenses` fails | 4 |
| No GNOME runtime | `org.gnome.Platform … not installed` | 5 |

## Corrective Actions
1. Install Go 1.27 or later from [go.dev](https://go.dev/dl/).
2. Set `HTTPS_PROXY` when your network needs it. Run `go mod download`.
3. Run `go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.19 generate`.
4. Run `scripts/licenses.sh`.
5. Run `flatpak install flathub org.gnome.Platform//51`, or set `RUNTIME` to the version you have.

## Escalation
Report at [GitHub Issues](https://github.com/FanSoftLab/mdman/issues). Add the full output and `go version`.

## Related Topics
- [CLI and Build Reference](../reference/cli-build-reference.md)
- [Concept: Reproducible Builds](../concepts/reproducible-builds.md)
