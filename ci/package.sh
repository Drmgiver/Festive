#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-only
# Copyright (C) 2026 Festive contributors
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
version=$(go run -buildvcs=false . version)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
pkg="$stage/Festive-$version"
mkdir -p "$pkg/source" "$pkg/THIRD-PARTY" "$root/dist"
git archive --format=tar HEAD | tar -xf - -C "$pkg/source"
cp README.md LICENSE "$pkg/"
cp -r packs "$pkg/calendars"
cp "$(go env GOROOT)/LICENSE" "$pkg/THIRD-PARTY/Go-LICENSE"
cp "$(go env GOROOT)/PATENTS" "$pkg/THIRD-PARTY/Go-PATENTS"
printf '%s\n' 'Festive own source: GPL-3.0-only.' 'Go runtime and standard library preserve original notices.' 'Go 1.25.5 source: https://go.dev/dl/go1.25.5.src.tar.gz' > "$pkg/THIRD-PARTY/NOTICE.txt"
sh build-all.sh "$pkg/bin"
(cd "$pkg"; find bin -type f -print0 | sort -z | xargs -0 file > BUILD-TARGETS.txt; 
printf '%s\n' 'Cross-compiled artifacts are unsigned previews. Build success is not native runtime or desktop notification verification. See the CI test jobs and README for current validation limits.' > TESTS.txt
find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS
sha256sum -c SHA256SUMS)
(cd "$stage"; zip -q -r "$root/dist/Festive-$version-GPLv3-preview.zip" "Festive-$version")
unzip -t "$root/dist/Festive-$version-GPLv3-preview.zip" | tail -1
sha256sum "$root/dist/Festive-$version-GPLv3-preview.zip"
