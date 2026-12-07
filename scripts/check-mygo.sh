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
go list -modfile="$tmp/check.mod" -m github.com/egoist/mygo
go test -modfile="$tmp/check.mod" ./...
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -modfile="$tmp/check.mod" -tags mygo_noinspector -o "$tmp/catalog.wasm" ./catalog
