#!/usr/bin/env bash
# 由 web/buying-power.html 產生：
#   docs/index.html  → GitHub Pages 手機網頁
#   app/index.html   → exe 內嵌頁面（不載入 Google 字型）
#   dist/T5-buying-power.exe
set -euo pipefail
cd "$(dirname "$0")"
HEAD='<!doctype html><html lang="zh-Hant"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">'
mkdir -p docs dist
VER=$(grep -o "const VER='[0-9.]*'" web/buying-power.html | grep -o "[0-9][0-9.]*")
echo "$VER" > VERSION
cp VERSION app/VERSION
cp assets/icon-180.png assets/icon-512.png docs/
{ echo "$HEAD"; grep -v 'claude:viewport-fit-sides' web/buying-power.html; } > docs/index.html
{ echo "$HEAD"; grep -v 'fonts.googleapis.com' web/buying-power.html | grep -v 'claude:viewport-fit-sides'; } > app/index.html
# exe 圖示：app/rsrc_windows_amd64.syso 由 app/winres.rc 產生（llvm-windres --target=pe-x86-64 -O coff）
(cd app && GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../dist/T5-buying-power.exe .)
cp dist/T5-buying-power.exe T5-buying-power.exe
echo "完成 v$VER：docs/index.html、T5-buying-power.exe"
