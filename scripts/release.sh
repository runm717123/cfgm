#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
  echo "Usage: bash scripts/release.sh vMAJOR.MINOR.PATCH[-PRERELEASE][+BUILD] [output-directory]" >&2
  exit 1
fi

tag=$1
number='(0|[1-9][0-9]*)'
identifier='(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)'
prerelease="(-${identifier}(\.${identifier})*)?"
metadata='(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?'
if [[ ! $tag =~ ^v${number}\.${number}\.${number}${prerelease}${metadata}$ ]]; then
  echo "Invalid release tag: $tag (expected vMAJOR.MINOR.PATCH with optional SemVer prerelease/build identifiers)" >&2
  exit 1
fi

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$root"
output=${2:-"$root/build/release/$tag"}
if [[ -e $output ]]; then
  echo "Output directory already exists: $output; choose a new directory." >&2
  exit 1
fi
mkdir -p -- "$output"
output=$(cd -- "$output" && pwd)
work_dir=$(mktemp -d)
trap 'rm -rf -- "$work_dir"' EXIT

mkdir -p "$work_dir/docs"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
  go build -mod=readonly -trimpath -buildvcs=false \
    -ldflags "-s -w -X main.version=$tag" \
    -o "$work_dir/cfgm" ./cmd/cfgm
cp README.md LICENSE "$work_dir/"
cp docs/automatic-discovery.md "$work_dir/docs/automatic-discovery.md"
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner \
  -C "$work_dir" -cf - cfgm README.md LICENSE docs/automatic-discovery.md \
  | gzip -n > "$output/cfgm_${tag}_linux_amd64.tar.gz"

(
  cd "$output"
  sha256sum "cfgm_${tag}_linux_amd64.tar.gz" > SHA256SUMS
)
cp installations/install.sh "$output/install.sh"
echo "Linux AMD64 release assets: $output"
