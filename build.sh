#!/usr/bin/env bash
# Build mdman for one or several platforms. MyGo needs no C compiler, so every
# platform builds on any computer that has Go.
set -Eeuo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

MODE=release
OS="$(go env GOHOSTOS)"
ARCH="$(go env GOHOSTARCH)"
RUN_TESTS=false
VERSION=""
DIST=dist

usage() {
  cat <<'USAGE'
Usage: ./build.sh [options]

  -mode MODE       release (default) or debug
  -os OS           linux, windows, darwin, or all (comma-separated)
  -arch ARCH       amd64, arm64, or all (comma-separated)
  -run-tests       Run the tests first; a failure stops the build
  -v, --version V  Application version (default: git tag or dev-SHA)
  -o DIR           Folder of the files (default: dist)
  -h, --help       Show this help

Examples:
  ./build.sh
  ./build.sh -os linux,windows -arch amd64 -v 0.1.0

Linux also gets .deb, .rpm and .tar.gz packages.
For a Flatpak of this computer, run scripts/flatpak.sh.
USAGE
}

while (($#)); do
  case "$1" in
    -mode) MODE="${2:?missing value for -mode}"; shift 2 ;;
    -os) OS="${2:?missing value for -os}"; shift 2 ;;
    -arch) ARCH="${2:?missing value for -arch}"; shift 2 ;;
    -run-tests) RUN_TESTS=true; shift ;;
    -v|--version) VERSION="${2:?missing value for version}"; shift 2 ;;
    -o) DIST="${2:?missing value for -o}"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done

[[ "$MODE" == release || "$MODE" == debug ]] || { echo "Invalid -mode: $MODE" >&2; exit 2; }
[[ "$OS" == all ]] && OS=linux,windows,darwin
[[ "$ARCH" == all ]] && ARCH=amd64,arm64
PLATFORMS=""
IFS=',' read -r -a OSS <<<"$OS"
IFS=',' read -r -a ARCHES <<<"$ARCH"
for os in "${OSS[@]}"; do
  case "$os" in linux|windows|darwin) ;; *) echo "Unsupported OS: $os" >&2; exit 2 ;; esac
  for arch in "${ARCHES[@]}"; do
    case "$arch" in amd64|arm64) ;; *) echo "Unsupported architecture: $arch" >&2; exit 2 ;; esac
    PLATFORMS+="${PLATFORMS:+,}$os/$arch"
  done
done

COMMIT="$(git rev-parse HEAD 2>/dev/null || echo unknown)"
if [[ -z "$VERSION" ]]; then
  VERSION="$(git describe --tags --exact-match 2>/dev/null || echo "dev-${COMMIT:0:7}")"
fi
VERSION="${VERSION#v}"
# The packages need a version in numbers.
PACKAGE_VERSION="$VERSION"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+ ]] || PACKAGE_VERSION=0.0.0
SOURCE="$(git remote get-url origin 2>/dev/null || echo local)"
# Never put a password of the address into the program.
SOURCE="$(sed -E 's#://[^/@]*@#://#' <<<"$SOURCE")"

if [[ "$RUN_TESTS" == true ]]; then
  go vet ./...
  CGO_ENABLED=0 go test ./...
fi

OUT="$(mktemp -d)"
trap 'rm -rf "$OUT"' EXIT
export CGO_ENABLED=0
export MYGO_LDFLAGS="-X main.version=$VERSION -X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) -X main.buildCommit=$COMMIT -X main.buildSource=$SOURCE"
MYGO="$(go list -m -f '{{.Path}}/cmd/mygo@{{.Version}}' github.com/egoist/mygo)"
FLAGS=()
[[ "$MODE" == debug ]] && FLAGS+=(-debug)

echo "mdman build: version=$VERSION mode=$MODE platforms=$PLATFORMS tests=$RUN_TESTS"
go run "$MYGO" build -platform "$PLATFORMS" -version "$PACKAGE_VERSION" -skip-installer -skip-dmg -skip-notarize -o "$OUT" "${FLAGS[@]}"

mkdir -p -- "$DIST"
built=()
take() { cp -- "$1" "$DIST/$2"; built+=("$2"); }
for platform in ${PLATFORMS//,/ }; do
  os="${platform%/*}" arch="${platform#*/}" from="$OUT/${platform/\//-}"
  case "$os" in
    windows) take "$from/mdman.exe" "mdman-windows-$arch.exe" ;;
    darwin)
      tar -C "$from" -czf "$OUT/app.tar.gz" mdman.app
      take "$OUT/app.tar.gz" "mdman-darwin-$arch.tar.gz"
      ;;
    linux)
      take "$from/mdman" "mdman-linux-$arch"
      for kind in deb rpm tar.gz; do
        file="$(find "$from" -maxdepth 1 -name "*.$kind" -print -quit)"
        [[ -z "$file" ]] || take "$file" "mdman-linux-$arch.$kind"
      done
      ;;
  esac
done
(cd -- "$DIST" && sha256sum -- "${built[@]}" >checksums.sha256)
printf "Built: $DIST/%s\n" "${built[@]}"
