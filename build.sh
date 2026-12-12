#!/usr/bin/env bash
# Linux 交叉编译 Windows exe（无需 cgo / Windows 环境）
set -euo pipefail
cd "$(dirname "$0")"

python3 tools/gen_assets.py
python3 tools/prepare_embed.py

cd app
export CGO_ENABLED=0 GOOS=windows GOARCH=amd64
command -v go-winres >/dev/null 2>&1 || go install github.com/tc-hib/go-winres@latest
go-winres make
go build -trimpath -ldflags "-s -w -H windowsgui" -o ../dist/RimeAnimeThemes.exe .
echo "OK: dist/RimeAnimeThemes.exe"