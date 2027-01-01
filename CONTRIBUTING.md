# Contributing to mdman

Thank you for contributing! This document outlines the contribution process.

## Code of Conduct
Be respectful, inclusive, and constructive. Follow the [Contributor Covenant](https://www.contributor-covenant.org/version/2/1/code_of_conduct/).

## How to Contribute

### Reporting Issues
- Search existing issues first.
- Provide: OS, version, steps to reproduce, expected vs actual behavior.

### Suggesting Features
- Open a feature request issue.
- Describe use case and expected behavior.
- Discuss before implementing large features.

### Pull Requests
1. Fork the repository.
2. Create a feature branch: `git checkout -b feat/my-feature`
3. Make changes.
4. Run tests and linters.
5. Update documentation (see below).
6. Submit PR with description and checklist.

## Documentation Requirements
**All user-facing changes require documentation updates.**

### Documentation Standards
We follow ISO/IEC/IEEE 26514 and ASD-STE100 (Simplified Technical English adaptation):

- **Task topics**: Goal, Prerequisites, Numbered steps (≤20 words/step), Expected result, Recovery
- **Concept topics**: Purpose, What it is, Key behaviors, Limitations
- **Reference topics**: Exact identifiers, values, defaults, examples
- **Troubleshooting**: Symptom, Conditions, Verified causes, Diagnostics, Actions
- **Style**: Active voice, concrete terms, glossary consistency, UI labels match `locales/en.json`

### Documentation Structure
```
docs/
├── getting-started/
├── concepts/
├── tasks/
├── reference/
├── troubleshooting/
├── appendix/
│   ├── glossary.md
│   ├── licenses.md
│   └── changelog.md
└── templates/
```

### Glossary
Add new terms to `docs/appendix/glossary.md`. Use exact spelling from `locales/en.json`.

### UI Strings
All user-facing text is in `locales/en.json` and `locales/uk.json`. Update both, and then run `mygo generate` (see below).

## Development Setup

### Prerequisites
- Go 1.27 or later. No C compiler is necessary.
- Linux: GTK 4.14 or later to run the app. Tests and builds work without it. On an older system, run the app as a Flatpak: `scripts/flatpak.sh`.

### Commands
```bash
go run . file.md          # Run
go test -race ./...       # Tests. They need no window
./build.sh                # Release files in dist/
scripts/licenses.sh       # After a change in go.mod

# After a change in locales/*.json
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.19 generate
# Mistakes in the use of signals
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.19 vet .

# Pictures of the window, to look at a change
MDMAN_PICTURES=/tmp/pictures go test -run Picture .
```

## Code Style

### Go
- Follow `gofmt` and `golangci-lint`.
- Run `go vet ./...` before commit.
- Run `golangci-lint run`. The linters are set in `.golangci.yml`.

### Commits
- Conventional commits: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`
- One logical change per commit.

## Testing
- Add tests for new functionality.
- Run `go test -race ./...`.
- For a UI change, look at the pictures and start the app: tests do not check GTK, the GPU, or the system dialogs.

## Release Process
1. Add the section of the version to `CHANGELOG.md` and `docs/appendix/changelog.md`. Its text goes into the release.
2. Commit everything and set `GITHUB_TOKEN`.
3. Run `scripts/release.sh X.Y.Z`. It builds the files, creates and pushes the tag, and publishes the GitHub release with [GoReleaser](https://goreleaser.com).

Add `--snapshot` to build and package without a tag and a release.

## Questions?
Open an issue.
