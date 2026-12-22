#!/bin/sh
# licenses.sh — collect the full license texts of everything inside the
# binaries into frontend/static/third-party-licenses.txt.
# Run it through `./build.sh licenses` after changing go.mod or the npm packages.
set -eu
export GOFLAGS=-buildvcs=false GOARCH=amd64 CGO_ENABLED=1 LC_ALL=C
OUT=frontend/static/third-party-licenses.txt
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# add NAME FILE — one text; components with the same text share it.
add() {
    sum=$(tr -d '\r' <"$2" | sha256sum | cut -c1-64)
    [ -f "$TMP/$sum.txt" ] || { tr -d '\r' <"$2" >"$TMP/$sum.txt"; echo "$sum" >>"$TMP/order"; }
    echo "$1" >>"$TMP/$sum.names"
}

add "mdman" LICENSE
add "SvelteMark (mdman is a port of it)" third_party/licenses/SvelteMark.txt
add "Go standard library and runtime" "$(go env GOROOT)/LICENSE"
add "Octicons (icons)" third_party/licenses/octicons.txt
add "Material Icons (icons)" third_party/licenses/material-icons.txt
add "Feather (icons)" third_party/licenses/feather.txt
add "Font Awesome Free (icons)" third_party/licenses/font-awesome.txt

for os in linux windows darwin; do
    GOOS=$os go list -tags desktop,production -deps \
        -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' . >>"$TMP/deps"
done
grep . "$TMP/deps" | sort -u >"$TMP/modules"
while IFS='|' read -r path version dir; do
    find "$dir" -type f \( -iname 'licen[sc]e*' -o -iname 'copying*' -o -iname 'notice*' -o -iname 'patents*' \) |
        grep -vE '/(licenses|testdata|cmd)/|\.go$' | sort >"$TMP/files" || true
    [ -s "$TMP/files" ] || { echo "no license file: $path" >&2; exit 1; }
    while read -r f; do
        add "$path $version (${f#"$dir"/})" "$f"
    done <"$TMP/files"
done <"$TMP/modules"

node frontend/bundled-packages.mjs >"$TMP/packages"
while IFS='|' read -r name version dir; do
    find "$dir" -maxdepth 1 -type f \( -iname 'licen[sc]e*' -o -iname 'copying*' -o -iname 'notice*' \) |
        grep -vE '\.m?js$' | sort >"$TMP/files" || true
    if [ ! -s "$TMP/files" ]; then
        # These packages are published without a license file.
        case "$name" in
            remark-math | rehype-katex) echo third_party/licenses/remark-math.txt ;;
            fastdom) echo third_party/licenses/fastdom.txt ;;
            *) echo "no license file: $name" >&2; exit 1 ;;
        esac >"$TMP/files"
    fi
    while read -r f; do
        add "npm $name $version ($(basename "$f"))" "$f"
    done <"$TMP/files"
done <"$TMP/packages"

line=================================================================================
{
    echo "The license of mdman and the licenses of the components inside it, in full."
    while read -r sum; do
        printf '\n%s\n' "$line"
        cat "$TMP/$sum.names"
        printf '%s\n\n' "$line"
        cat "$TMP/$sum.txt"
    done <"$TMP/order"
} >"$OUT"
echo "$OUT: $(wc -l <"$TMP/modules") Go modules, $(wc -l <"$TMP/packages") npm packages, $(wc -l <"$TMP/order") texts"
