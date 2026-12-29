#!/bin/sh
# AirScan-QR · 跨平台构建：Windows / Linux / macOS 各出一个免安装二进制
# 依赖：安装了 Go 的机器上运行 sh build.sh（页面与 wasm 已内嵌，产物单个文件即可分发）
set -e
cd "$(dirname "$0")"

DIST=dist
LDFLAGS="-s -w"
mkdir -p "$DIST"

GOOS=windows GOARCH=amd64 go build -ldflags "$LDFLAGS" -o "$DIST/AirScan-QR-windows-amd64.exe" .
GOOS=linux   GOARCH=amd64 go build -ldflags "$LDFLAGS" -o "$DIST/AirScan-QR-linux-amd64" .
GOOS=darwin  GOARCH=arm64 go build -ldflags "$LDFLAGS" -o "$DIST/AirScan-QR-macos-arm64" .

ls -lh "$DIST"
