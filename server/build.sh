#!/usr/bin/env bash
# 跨平台构建 reader-server 二进制
# 输出到 ../dist/

set -e
cd "$(dirname "$0")"

OUT=../dist
mkdir -p "$OUT"

LDFLAGS="-s -w"

build() {
  local goos=$1 goarch=$2 ext=$3
  local target="reader-server-${goos}-${goarch}${ext}"
  echo ">> $target"
  GOOS=$goos GOARCH=$goarch CGO_ENABLED=0 go build -ldflags "$LDFLAGS" -o "$OUT/$target" .
}

build darwin  amd64 ""
build darwin  arm64 ""
build linux   amd64 ""
build windows amd64 ".exe"

echo
echo "Done. Binaries in $OUT/:"
ls -lh "$OUT"
