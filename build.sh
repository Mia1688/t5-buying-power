#!/usr/bin/env bash
# 由 web/buying-power.html 產生 exe 內嵌的頁面，再編譯 Windows 執行檔
set -euo pipefail
cd "$(dirname "$0")"
{ echo '<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">'
  grep -v 'fonts.googleapis.com' web/buying-power.html | grep -v 'claude:viewport-fit-sides'; } > app/index.html
mkdir -p dist
(cd app && GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../dist/T5-buying-power.exe .)
echo "完成：dist/T5-buying-power.exe"
