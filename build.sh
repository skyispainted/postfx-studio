#!/usr/bin/env bash
# Build everything:
#   web/engine.js     the wasm engine bundled for the page (open web/index.html)
#   bin/postfx.exe    the same engine as a CLI, for make_asset.py / batch runs
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin tmp

# GOAMD64=v1: no fused multiply-add on x86, so native output equals wasm
GOAMD64=v1 go build -trimpath -o bin/postfx.exe ./cmd/postfx
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o tmp/postfx.wasm ./cmd/wasm
node tools/bundle.js "$(go env GOROOT)/lib/wasm/wasm_exec.js" tmp/postfx.wasm web/engine.js
echo "bin/postfx.exe, web/engine.js"
