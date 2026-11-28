#!/usr/bin/env bash
set -euo pipefail
cd /src

TARGET="${1:-all}"

echo "==> go mod tidy"
go mod tidy

build_linux() {
  echo "==> Building Linux (amd64)"
  wails build -clean -platform linux/amd64 -tags webkit2_41 -o griyagit
  mkdir -p dist/linux
  cp build/bin/griyagit dist/linux/griyagit

  echo "==> Packaging .deb via nfpm"
  VERSION="${APP_VERSION:-0.1.0}" nfpm package \
    --config build/docker/nfpm.yaml \
    --packager deb \
    --target dist/linux/griyagit_${APP_VERSION:-0.1.0}_amd64.deb
}

build_windows() {
  echo "==> Building Windows (amd64, cross-compile via mingw)"
  CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ \
    wails build -clean -platform windows/amd64 -nsis -o griyagit.exe
  mkdir -p dist/windows
  cp build/bin/griyagit.exe dist/windows/ 2>/dev/null || true
  cp build/bin/*-installer.exe dist/windows/ 2>/dev/null || true
}

case "$TARGET" in
  linux) build_linux ;;
  windows) build_windows ;;
  all) build_linux && build_windows ;;
  *) echo "Target tidak dikenal: $TARGET (pilih: linux|windows|all)"; exit 1 ;;
esac

echo "==> Selesai. Lihat folder dist/"
