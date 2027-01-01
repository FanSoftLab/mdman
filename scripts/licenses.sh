#!/bin/sh
# Collect the full license texts of everything inside the program into
# third_party/licenses.txt, which the help shows. Run it after changing go.mod.
set -eu
cd "$(dirname "$0")/.."
export GOFLAGS=-buildvcs=false GOARCH=amd64 CGO_ENABLED=0 LC_ALL=C
OUT=third_party/licenses.txt
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# add NAME FILE — one text; components with the same text share it.
add() {
    sum=$(tr -d '\r' <"$2" | sha256sum | cut -c1-64)
    [ -f "$TMP/$sum.txt" ] || { tr -d '\r' <"$2" >"$TMP/$sum.txt"; echo "$sum" >>"$TMP/order"; }
    echo "$1" >>"$TMP/$sum.names"
}

add "mdman" LICENSE
add "Go standard library and runtime" "$(go env GOROOT)/LICENSE"
add "STIX Two Math (font)" fonts/OFL.txt
add "Octicons (icons)" third_party/licenses/octicons.txt
add "Material Icons (icons)" third_party/licenses/material-icons.txt
add "Feather (icons)" third_party/licenses/feather.txt
add "Font Awesome Free (icons)" third_party/licenses/font-awesome.txt

for os in linux windows darwin; do
    GOOS=$os go list -deps \
        -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' . >>"$TMP/deps"
done
grep . "$TMP/deps" | sort -u >"$TMP/modules"
while IFS='|' read -r path version dir; do
    find "$dir" -type f \( -iname 'licen[sc]e*' -o -iname 'copying*' -o -iname 'notice*' -o -iname 'patents*' -o -iname 'ofl*' \) |
        grep -vE '/(testdata|cmd|examples|packages|plugins|benchmarks)/|\.go$' | sort >"$TMP/files" || true
    [ -s "$TMP/files" ] || { echo "no license file: $path" >&2; exit 1; }
    while read -r f; do
        add "$path $version (${f#"$dir"/})" "$f"
    done <"$TMP/files"
done <"$TMP/modules"

line="================================================================================"
{
    echo "The license of mdman and the licenses of the components inside it, in full."
    while read -r sum; do
        printf '\n%s\n' "$line"
        cat "$TMP/$sum.names"
        printf '%s\n\n' "$line"
        cat "$TMP/$sum.txt"
    done <"$TMP/order"
} >"$OUT"
echo "$OUT: $(wc -l <"$TMP/modules") Go modules, $(wc -l <"$TMP/order") texts"
