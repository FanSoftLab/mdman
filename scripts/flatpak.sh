#!/bin/sh
# Build mdman and install it as a Flatpak of the current user. MyGo needs GTK 4.14,
# which Ubuntu 22.04 does not have; the GNOME runtime does.
#
#   scripts/flatpak.sh
#   flatpak run com.fansoftlab.mdman file.md
#   flatpak uninstall --user com.fansoftlab.mdman
#
# RUNTIME=50 takes another version of org.gnome.Platform, NO_INSTALL=1 only builds.
set -eu
cd "$(dirname "$0")/.."

app=com.fansoftlab.mdman
runtime=${RUNTIME:-51}
arch=$(flatpak --default-arch)
commit=$(git rev-parse HEAD 2>/dev/null || echo unknown)
version=${VERSION:-$(git describe --tags --exact-match 2>/dev/null || echo "dev-$(echo "$commit" | cut -c1-7)")}
work=build/flatpak
dir=$work/app

rm -rf "$work"
mkdir -p "$dir/files/bin" "$dir/files/share/applications" "$dir/files/share/icons/hicolor/scalable/apps" "$dir/var"
CGO_ENABLED=0 go build -trimpath -o "$dir/files/bin/mdman" -ldflags "-s -w -X main.version=$version \
	-X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) -X main.buildCommit=$commit" .
cp build/appicon.svg "$dir/files/share/icons/hicolor/scalable/apps/$app.svg"
sed -e "s/^Icon=.*/Icon=$app/" -e "s/^StartupWMClass=.*/StartupWMClass=$app/" build/mdman.desktop \
	>"$dir/files/share/applications/$app.desktop"

cat >"$dir/metadata" <<EOF
[Application]
name=$app
runtime=org.gnome.Platform/$arch/$runtime
sdk=org.gnome.Sdk/$arch/$runtime
EOF

# The network is for the pictures of documents, and to hand a page to print to the
# browser.
flatpak build-finish "$dir" --command=mdman --share=ipc --share=network \
	--socket=wayland --socket=fallback-x11 --device=dri --filesystem=host
flatpak build-export --disable-sandbox "$work/repo" "$dir"
[ -n "${NO_INSTALL:-}" ] || flatpak install --user --noninteractive --or-update --no-deps "$PWD/$work/repo" "$app"
