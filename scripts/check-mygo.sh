#!/bin/sh
# Exercise a candidate engine against the working tree without changing its dependency files.
set -eu
if [ "$#" -ne 1 ]; then
  echo 'Usage: scripts/check-mygo.sh vX.Y.Z' >&2
  exit 2
fi
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOWORK=off
cp go.mod "$tmp/check.mod"
cp go.sum "$tmp/check.sum"
go get -modfile="$tmp/check.mod" "github.com/egoist/mygo@$1"
version=$(go list -modfile="$tmp/check.mod" -m -f '{{.Version}}' github.com/egoist/mygo)
echo "Checking MyGo $version"
GOBIN="$tmp" go install "github.com/egoist/mygo/cmd/mygo@$version"
# The CLI starts its own Go processes. Point those at the same candidate module.
GOFLAGS="${GOFLAGS:+$GOFLAGS }\"-modfile=$tmp/check.mod\"" "$tmp/mygo" vet .
go test -modfile="$tmp/check.mod" ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -modfile="$tmp/check.mod" -tags mygo_noinspector -o "$tmp/catalog.wasm" ./catalog
