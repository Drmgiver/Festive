#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-only
# Copyright (C) 2027 Festive contributors
# Build a user-independent Debian package from a clean Festive source tree.
set -eu
cd "$(dirname "$0")/../.."
repo=$(pwd)
arch=${1:-amd64}
out=${2:-"$repo/dist"}
case "$arch" in
    amd64|arm64) goarch=$arch ;;
    i386) goarch=386 ;;
    *) printf '%s\n' "Unsupported Debian architecture: $arch" >&2; exit 2 ;;
esac
version=$(go run -buildvcs=false . version)
case "$version" in *[!0-9.]*|'') exit 2 ;; esac
pkgversion="$version-1"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT HUP INT TERM
pkg="$stage/pkg"
doc="$pkg/usr/share/doc/festive-greetings"
mkdir -p "$pkg/DEBIAN" "$pkg/usr/bin" "$doc" "$out"

# Build a static binary, independent of the Go toolchain on the recipient.
GOOS=linux GOARCH="$goarch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$pkg/usr/bin/festive" .
chmod 755 "$pkg/usr/bin/festive"
cp README.md "$doc/README.md"
cp LICENSE "$doc/LICENSE"
cp "$(go env GOROOT)/LICENSE" "$doc/Go-LICENSE"
cp "$(go env GOROOT)/PATENTS" "$doc/Go-PATENTS"
# Ship the app's complete corresponding source, including the packaging
# and test scripts, alongside the binary. No private files or build cache.
mkdir -p "$stage/source/Festive-$version"
for item in LICENSE README.md go.mod ./*.go build-all.sh packs portable ci packaging .github; do
    cp -R "$item" "$stage/source/Festive-$version/"
done
tar -C "$stage/source" -czf "$doc/source.tar.gz" "Festive-$version"
cat > "$doc/copyright" <<'COPY'
Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/
Upstream-Name: Festive
Source: https://github.com/Drmgiver/Festive

Files: *
Copyright: 2026-2027 Festive contributors
License: GPL-3.0-only
 See the complete license in /usr/share/doc/festive-greetings/LICENSE.

Files: usr/bin/festive
Copyright: 2026-2027 Festive contributors; The Go Authors
License: GPL-3.0-only and BSD-3-Clause
 Festive source uses GPL-3.0-only. Go's runtime and standard library
 retain their original license and patent notices; see Go-LICENSE and
 Go-PATENTS in this directory.
COPY
cat > "$doc/README.Debian" <<'DOC'
Install the downloaded package: sudo apt install ./festive-greetings_VERSION_ARCH.deb
As your ordinary desktop user, run festive install to enable or migrate the
existing per-user startup registration (including Tres/Labwc). Existing
calendar choices, sent markers and catch-up preferences are retained.
Log out and in for the new startup path to take effect.
Run festive check for an immediate greeting check and festive status to inspect.
Apt upgrades keep /usr/bin/festive stable. For the next log-in, the daemon uses
the updated binary. Package installation never changes anyone's home directory.
Before removing the package, run festive uninstall as your desktop user to
remove only its per-user startup entry and preserve preferences, then
sudo apt remove festive-greetings.
DOC

size=$(du -sk "$pkg/usr" | cut -f1)
cat > "$pkg/DEBIAN/control" <<CTRL
Package: festive-greetings
Version: $pkgversion
Section: utils
Priority: optional
Architecture: $arch
Maintainer: Festive contributors
Installed-Size: $size
Depends: libnotify-bin | zenity
Recommends: zenity
Homepage: https://github.com/Drmgiver/Festive
Description: Private offline desktop holiday greetings
 Choose calendar packs and receive greetings automatically upon desktop
 login. Includes a configurable catch-up window for belated greetings,
 Linux XDG and Labwc integration, and per-user duplicate prevention.
CTRL
dpkg-deb --root-owner-group --build "$pkg" "$out/festive-greetings_${pkgversion}_${arch}.deb"
