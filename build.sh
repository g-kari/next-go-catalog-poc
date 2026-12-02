#!/bin/sh
set -eu
cd "$(dirname "$0")"
: "${GO:=go}"
mkdir -p generated/items
cp 'app/api/go/items/[id]/route.go' generated/items/route.go
CGO_ENABLED=0 GOOS=js GOARCH=wasm GOTOOLCHAIN=local "$GO" build -buildvcs=false -trimpath -ldflags='-s -w' -o catalog.wasm ./cmd/wasm
cp "$("$GO" env GOROOT)/lib/wasm/wasm_exec.js" wasm_exec.js
