#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

tag="${1:?Usage: build-release.sh vX.Y.Z}"
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo 'Use a stable vX.Y.Z tag.' >&2; exit 1; }
test "$(git rev-parse "refs/tags/$tag^{commit}")" = "$(git rev-parse HEAD)"
version="${tag#v}"
export CGO_ENABLED=0 GOOS=linux GOTOOLCHAIN=local
export SOURCE_DATE_EPOCH="$(git show -s --format=%ct HEAD)"
rm -rf dist
mkdir -p dist
go vet ./...

# Include redistribution notices alongside the binaries and inside each .deb.
cp LICENSE dist/LICENSE
{
  printf 'Go standard library\n\n'
  cat "$(go env GOROOT)/LICENSE"
  go list -mod=readonly -deps \
    -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' ./cmd/lumen | sort -u |
    while IFS='|' read -r module module_version directory; do
      [ -n "$module" ] || continue
      printf '\n\n===== %s %s =====\n' "$module" "$module_version"
      find "$directory" -maxdepth 1 -type f \
        \( -iname 'LICENSE*' -o -iname 'COPYING*' -o -iname 'NOTICE*' \) \
        -exec sh -c 'for file do printf "\n--- %s ---\n" "${file##*/}"; cat "$file"; done' sh {} +
    done
} > dist/THIRD_PARTY_NOTICES.txt

for arch in amd64 arm64; do
  binary="dist/lumen-linux-$arch"
  GOARCH="$arch" go build -mod=readonly -trimpath -buildvcs=true \
    -ldflags="-X github.com/Miklakapi/lumen/internal/version.releaseVersion=$tag" \
    -o "$binary" ./cmd/lumen
  bash scripts/build-deb.sh "$version" "$arch" "$binary"
done
cd dist
sha256sum lumen-linux-* lumen_*.deb LICENSE THIRD_PARTY_NOTICES.txt > SHA256SUMS
