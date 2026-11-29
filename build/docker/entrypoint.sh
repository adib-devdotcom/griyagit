#!/usr/bin/env bash
set -euo pipefail
cd /src

TARGET="${1:-all}"

echo "==> go mod tidy"
go mod tidy

# Info build yang ditampilkan badge di app (lihat version.go). Channel "dev"
# (default) menampilkan badge; build rilis pakai APP_CHANNEL=release.
BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
GIT="git -c safe.directory=/src -C /src"
COMMIT="$($GIT rev-parse --short HEAD 2>/dev/null || true)"
if [ -n "$COMMIT" ] && [ -n "$($GIT status --porcelain --untracked-files=no 2>/dev/null)" ]; then
  COMMIT="${COMMIT}+"
fi
LDFLAGS="-X main.Version=${APP_VERSION:-0.1.0} -X main.BuildTime=${BUILD_TIME} -X main.Commit=${COMMIT} -X main.Channel=${APP_CHANNEL:-dev}"
echo "==> Versi ${APP_VERSION:-0.1.0} | channel ${APP_CHANNEL:-dev} | build ${BUILD_TIME} | commit ${COMMIT:-?}"

build_linux() {
  echo "==> Building Linux (amd64)"
  wails build -clean -platform linux/amd64 -tags webkit2_41 -ldflags "$LDFLAGS" -o griyagit
  mkdir -p dist/linux
  cp build/bin/griyagit dist/linux/griyagit
  # Docker jalan sebagai root; `wails build -clean` membuat build/bin dengan
  # izin 700 milik root, sehingga user host tidak bisa masuk. Buka foldernya
  # dan pastikan binary bisa dieksekusi.
  chmod 755 build/bin
  chmod +x build/bin/griyagit dist/linux/griyagit

  echo "==> Packaging .deb via nfpm"
  VERSION="${APP_VERSION:-0.1.0}" nfpm package \
    --config build/docker/nfpm.yaml \
    --packager deb \
    --target dist/linux/griyagit_${APP_VERSION:-0.1.0}_amd64.deb

  echo "==> Packaging .rpm via nfpm (Fedora/openSUSE)"
  VERSION="${APP_VERSION:-0.1.0}" nfpm package \
    --config build/docker/nfpm.yaml \
    --packager rpm \
    --target dist/linux/griyagit-${APP_VERSION:-0.1.0}-1.x86_64.rpm

  echo "==> Packaging Arch (.pkg.tar.zst) via nfpm"
  VERSION="${APP_VERSION:-0.1.0}" nfpm package \
    --config build/docker/nfpm.yaml \
    --packager archlinux \
    --target dist/linux/griyagit-${APP_VERSION:-0.1.0}-1-x86_64.pkg.tar.zst

  build_appimage
}

build_appimage() {
  echo "==> Packaging AppImage via linuxdeploy (universal, jalan di distro apapun)"
  local appdir="dist/linux/AppDir"
  rm -rf "$appdir"
  mkdir -p "$appdir"

  # WebKitGTK butuh helper process (WebKitWebProcess dkk) yang gak ikut
  # ter-bundle otomatis oleh linuxdeploy karena bukan dependency link-time.
  # Tanpa ini AppImage cuma jalan di mesin yang kebetulan punya webkit2gtk.
  # Path helper di-hardcode di libwebkit2gtk (WEBKIT_EXEC_PATH gak dihormati
  # di build produksi), jadi lokasinya dibuat sama persis dengan path host
  # (usr/lib/x86_64-linux-gnu/webkit2gtk-4.1) lalu di-patch jadi relatif di bawah.
  local wk_src
  wk_src="$(dirname "$(find /usr/lib -name WebKitWebProcess -print -quit)")"
  local wk_dst="$appdir/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1"
  mkdir -p "$wk_dst"
  cp -a "$wk_src"/WebKit*Process "$wk_src"/injected-bundle "$wk_dst"/
  # Helper nyari libwebkit2gtk di usr/lib (dua level di atas dirinya).
  for h in "$wk_dst"/WebKit*Process; do patchelf --set-rpath '$ORIGIN/../..' "$h"; done

  mkdir -p "$appdir/apprun-hooks"
  cp build/linux/webkit-apprun-hook.sh "$appdir/apprun-hooks/webkit-env.sh"

  # --executable tiap helper: linuxdeploy ikut bundle library yang
  # mereka butuhkan (libwebkit2gtk, libjavascriptcoregtk, dst).
  ARCH=x86_64 linuxdeploy \
    --appdir "$appdir" \
    --executable build/bin/griyagit \
    --executable "$wk_dst/WebKitWebProcess" \
    --executable "$wk_dst/WebKitNetworkProcess" \
    --executable "$wk_dst/WebKitGPUProcess" \
    --desktop-file build/linux/griyagit.desktop \
    --icon-file build/linux/griyagit.png \
    --plugin gtk

  # Patch path hardcoded helper WebKit: "/usr" -> "././" (4 byte -> 4 byte, jadi
  # hasilnya "././/lib/..."; slash ganda valid di POSIX). Panjang HARUS sama,
  # kalau gak, offset ELF geser dan library korup. Path relatif ini di-resolve
  # dari cwd, yang di-set ke $APPDIR/usr oleh apprun hook.
  local wk_lib="$appdir/usr/lib/libwebkit2gtk-4.1.so.0"
  local size_before size_after
  size_before=$(stat -c %s "$wk_lib")
  LC_ALL=C sed -i \
    's|/usr/lib/x86_64-linux-gnu/webkit2gtk-4\.1|././/lib/x86_64-linux-gnu/webkit2gtk-4.1|g' \
    "$wk_lib"
  size_after=$(stat -c %s "$wk_lib")
  if [ "$size_before" != "$size_after" ]; then
    echo "!! patch WebKit mengubah ukuran lib ($size_before -> $size_after), library korup"; exit 1
  fi
  if grep -aq '/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1' "$wk_lib"; then
    echo "!! patch path WebKit gagal, AppImage bakal rusak di distro tanpa webkit2gtk"; exit 1
  fi

  ARCH=x86_64 appimagetool "$appdir" \
    "dist/linux/griyagit-${APP_VERSION:-0.1.0}-x86_64.AppImage"
  rm -rf "$appdir"
}

build_windows() {
  echo "==> Building Windows (amd64, cross-compile via mingw)"
  CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ \
    wails build -clean -platform windows/amd64 -nsis -ldflags "$LDFLAGS" -o griyagit.exe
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
