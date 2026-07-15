#!/usr/bin/env bash
set -euo pipefail

version=${VERSION:-dev}
output=${OUTPUT_DIR:-dist}
ldflags="-s -w -X main.version=${version}"
mkdir -p "$output"

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64; do
  os=${target%/*}
  arch=${target#*/}
  directory="gloc_${version}_${os}_${arch}"
  stage=$(mktemp -d)
  trap 'rm -rf "$stage"' EXIT

  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "$ldflags" -o "$stage/gloc" ./cmd/gloc
  cp README.md LICENSE "$stage/"
  tar -C "$stage" -czf "$output/${directory}.tar.gz" gloc README.md LICENSE
  rm -rf "$stage"
  trap - EXIT
done

(
  cd "$output"
  shasum -a 256 ./*.tar.gz > checksums.txt
)
