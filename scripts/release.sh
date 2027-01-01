#!/usr/bin/env bash
# Build the release files, tag the commit and publish with GoReleaser.
#   scripts/release.sh X.Y.Z              needs GITHUB_TOKEN
#   scripts/release.sh X.Y.Z --snapshot   build and package only
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION="${1:-}"
VERSION="${VERSION#v}"
if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$ ]]; then
  echo "Usage: $0 X.Y.Z [--snapshot]" >&2
  exit 1
fi
TAG="$VERSION"
export GORELEASER_CURRENT_TAG="$TAG"

SNAPSHOT=false
case "${2:-}" in
  "") ;;
  --snapshot) SNAPSHOT=true ;;
  *) echo "Unknown option: $2" >&2; exit 1 ;;
esac

# Check everything that can fail before the long build.
if [[ "$SNAPSHOT" == false ]]; then
  [[ -z "$(git status --porcelain)" ]] || { echo "Commit or stash the changes first." >&2; exit 1; }
  git remote get-url origin >/dev/null || { echo "Add the GitHub remote first." >&2; exit 1; }
  : "${GITHUB_TOKEN:?set GITHUB_TOKEN to publish}"
  if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null && [[ "$(git rev-parse "$TAG^{commit}")" != "$(git rev-parse HEAD)" ]]; then
    echo "Tag $TAG is on another commit." >&2
    exit 1
  fi
fi

# The text of the release is the section of the version in CHANGELOG.md.
NOTES="$(mktemp)"
trap 'rm -f "$NOTES"' EXIT
awk -v head="## [$VERSION]" 'index($0, head) == 1 { on = 1; next } /^(## |---$)/ { on = 0 } on' CHANGELOG.md >"$NOTES"
grep -q '[^[:space:]]' "$NOTES" || { echo "CHANGELOG.md has no section [$VERSION]." >&2; exit 1; }

# No file of an older build may get into the release.
rm -f dist/mdman-linux-amd64{,.deb,.rpm,.tar.gz} dist/mdman-windows-amd64.exe
./build.sh -os linux,windows -arch amd64 -run-tests -v "$VERSION"

if [[ "$SNAPSHOT" == true ]]; then
  goreleaser release --snapshot --clean
  exit 0
fi

git rev-parse -q --verify "refs/tags/$TAG" >/dev/null || git tag -a "$TAG" -m "$TAG"
git push origin "$TAG"
goreleaser release --clean --release-notes "$NOTES"
