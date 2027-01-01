#!/usr/bin/env bash
# Builds the Windows x64 client (kourosh.exe) and the CLI search tool.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
OUT="${OUT:-$ROOT/dist}"
mkdir -p "$OUT"
python3 "$ROOT/assets/make_icons.py" >/dev/null 2>&1 || echo "icon generation skipped (install Pillow)"
cd "$ROOT/core"
echo "== building kourosh.exe (windows/amd64) =="
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o "$OUT/kourosh.exe" ./cmd/kourosh-win
echo "== building ksearch (host, for testing the search engine) =="
go build -trimpath -ldflags "-s -w" -o "$OUT/ksearch" ./cmd/ksearch
ls -la "$OUT"
