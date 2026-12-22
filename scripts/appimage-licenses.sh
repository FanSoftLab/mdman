#!/bin/sh
# appimage-licenses.sh APPDIR — add the license files of the bundled Debian
# libraries to the AppDir. linuxdeploy adds only a part of them.
set -eu
DOC="$1/usr/share/doc"
mkdir -p "$DOC"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

find "$1/usr/lib" -name '*.so*' \( -type f -o -type l \) >"$TMP/libs"
while read -r lib; do
    # Search by name: dpkg can record /lib where the file is in /usr/lib.
    dpkg -S "*/$(basename "$lib")" 2>/dev/null | sed 's|: /.*||' | tr -d ' ' | tr ',' '\n' >"$TMP/owners"
    [ -s "$TMP/owners" ] || { echo "no Debian package for $lib" >&2; exit 1; }
    cat "$TMP/owners" >>"$TMP/all"
done <"$TMP/libs"

{
    echo "The Debian packages of the libraries in this AppImage, without changes to their source code."
    echo "To get the source code, open the link of the package."
    echo
    sort -u "$TMP/all" | while read -r pkg; do
        name=${pkg%%:*}
        mkdir -p "$DOC/$name"
        cp -L "/usr/share/doc/$name/copyright" "$DOC/$name/copyright"
        dpkg-query -W -f '${binary:Package} ${Version}: https://snapshot.debian.org/package/${source:Package}/${source:Version}/\n' "$pkg"
    done
} >"$TMP/sources"
cp "$TMP/sources" "$DOC/SOURCES.txt"

# The copyright files refer to these texts (LGPL, GPL, Apache and others).
mkdir -p "$1/usr/share/common-licenses"
cp -L /usr/share/common-licenses/* "$1/usr/share/common-licenses/"
echo "AppImage licenses: $(sort -u "$TMP/all" | wc -l) packages"
