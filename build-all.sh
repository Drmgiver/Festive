#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-only
# Copyright (C) 2026 Festive contributors
set -eu
cd "$(dirname "$0")"
out="${1:-../bin}"
mkdir -p "$out"
for pair in linux/amd64 linux/arm64 linux/386 windows/amd64 windows/arm64 windows/386 darwin/amd64 darwin/arm64 freebsd/amd64 freebsd/arm64 openbsd/amd64 netbsd/amd64 dragonfly/amd64; do
 os="${pair%/*}"
 arch="${pair#*/}"
 d="$out/$os-$arch"
 mkdir -p "$d"
 if [ "$os" = windows ]; then
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$d/festive.exe" .
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w -H=windowsgui' -o "$d/festive-background.exe" .
 else
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o "$d/festive" .
 fi
done
